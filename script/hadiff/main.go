// SPDX-License-Identifier: MIT
// Copyright (C) 2026 The go-ha-catalog Authors.

// Command hadiff compares two catalog snapshots and classifies the change.
//
// It exists to drive the unattended release: the workflow needs to know whether
// a regenerated catalog is a minor bump, a major one, or nothing at all.
//
// "Breaking" means a fact a consumer may rely on is gone or changed:
//
//   - a generated Go constant disappeared (a compile error downstream) or
//     changed its value (Valid and the wire value move under the same name).
//     The constants are computed with script/gen's own rule
//     (script/internal/vocab), not from the raw values, so a regeneration that
//     re-points a constant cannot pass as an addition;
//   - a data-only fact disappeared: an object key in any table (a schema key,
//     a device class, an abbreviation, an ambiguous unit), a member of a list
//     (a unit, a state class), a whole table file, or a schema key's
//     `required` flag flipped in either direction;
//   - a constraint tightened on something that already existed (changed_data):
//     a key added to an existing schema with `required: true`, an `allowed`
//     whitelist appearing on a key, a changed `type` or `discriminator`, an
//     `exclusive` or `inclusive` group appearing on or changing for a key,
//     and a `*required_one_of` list of key groups appearing or changing,
//     unless it is or becomes empty. So does the first entry of a class in a
//     table that lists what the class allows (its units, its state classes):
//     a class without an entry is not constrained, so the entry refuses
//     payloads that were valid. The entry of a class that is new itself is an
//     addition;
//   - a scalar that is a fact of its own changed (changed_data): the bit of a
//     feature, what an abbreviation stands for, what an ambiguous unit is
//     rewritten to.
//
// Everything else is additive: a new key, a changed default, a changed icon,
// a wider whitelist, a `type` where none was recorded, the first keys of an
// object that recorded none, an empty `*required_one_of` list, and every
// constraint that vanished — an `allowed` whitelist, a `type`, an exclusive or
// inclusive group, a `*required_one_of` list gone or emptied. Removing a
// constraint only loosens what Home Assistant accepts; the key it sat on is
// the fact, and its removal stays breaking. Additive is data a consumer looks
// up at runtime that no longer-standing fact contradicts. Defaults churn
// between Home Assistant releases and are left out on purpose.
//
// Exit codes: 0 identical, 1 additive, 2 breaking, 3 error (nothing is written
// to stdout then; a collision in either catalog is an error, as it is for
// script/gen).
package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"sort"
	"strconv"
	"strings"
	"unicode"

	"sukramj.dev/go-ha-catalog/script/internal/vocab"
)

const (
	exitIdentical = 0
	exitAdditive  = 1
	exitBreaking  = 2
	exitError     = 3
)

// constants maps every generated constant's Go name to its value.
type constants map[string]string

// result is the JSON contract the release workflows read.
type result struct {
	Verdict     string   `json:"verdict"`      // identical | additive | breaking
	Bump        string   `json:"bump"`         // none | minor | major
	Added       []string `json:"added"`        // new constants: Name = "value"
	Removed     []string `json:"removed"`      // vanished constants: Name = "value"
	Changed     []string `json:"changed"`      // constants whose value changed
	RemovedData []string `json:"removed_data"` // vanished data-only facts
	ChangedData []string `json:"changed_data"` // tightened data-only facts
	DataChanged bool     `json:"data_changed"` // any table file differs
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// run is main without the process: it returns the exit code.
func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("hadiff", flag.ContinueOnError)
	fs.SetOutput(stderr)
	oldDir := fs.String("old", "", "previous data/ directory")
	newDir := fs.String("new", "", "regenerated data/ directory")
	format := fs.String("format", "text", "text or json")
	if err := fs.Parse(args); err != nil {
		return exitError
	}
	if *oldDir == "" || *newDir == "" {
		_, _ = fmt.Fprintln(stderr, "hadiff: -old and -new are required")
		return exitError
	}
	if *format != "text" && *format != "json" {
		_, _ = fmt.Fprintf(stderr, "hadiff: -format %q: want text or json\n", *format)
		return exitError
	}

	res, code, err := compare(*oldDir, *newDir)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "hadiff:", err)
		return exitError
	}

	if *format == "json" {
		enc := json.NewEncoder(stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(res); err != nil {
			_, _ = fmt.Fprintln(stderr, "hadiff:", err)
			return exitError
		}
		return code
	}
	writeText(stdout, res)
	return code
}

// compare classifies the change from oldDir to newDir.
func compare(oldDir, newDir string) (res result, code int, err error) {
	oldC, err := load(oldDir)
	if err != nil {
		return res, exitError, err
	}
	newC, err := load(newDir)
	if err != nil {
		return res, exitError, err
	}
	dataChanged, err := treesDiffer(oldDir, newDir)
	if err != nil {
		return res, exitError, err
	}
	removedData, changedData, err := dataFacts(oldDir, newDir)
	if err != nil {
		return res, exitError, err
	}

	res = result{
		Added:       []string{},
		Removed:     []string{},
		Changed:     []string{},
		RemovedData: removedData,
		ChangedData: changedData,
		DataChanged: dataChanged,
	}
	for name, v := range newC {
		if _, ok := oldC[name]; !ok {
			res.Added = append(res.Added, fmt.Sprintf("%s = %q", name, v))
		}
	}
	for name, v := range oldC {
		nv, ok := newC[name]
		switch {
		case !ok:
			res.Removed = append(res.Removed, fmt.Sprintf("%s = %q", name, v))
		case nv != v:
			res.Changed = append(res.Changed, fmt.Sprintf("%s: %q -> %q", name, v, nv))
		}
	}
	sort.Strings(res.Added)
	sort.Strings(res.Removed)
	sort.Strings(res.Changed)

	switch {
	case len(res.Removed) > 0 || len(res.Changed) > 0 || len(res.RemovedData) > 0 || len(res.ChangedData) > 0:
		res.Verdict, res.Bump, code = "breaking", "major", exitBreaking
	case len(res.Added) > 0 || dataChanged:
		res.Verdict, res.Bump, code = "additive", "minor", exitAdditive
	default:
		res.Verdict, res.Bump, code = "identical", "none", exitIdentical
	}
	return res, code, nil
}

func writeText(w io.Writer, res result) {
	_, _ = fmt.Fprintf(w, "verdict: %s (bump: %s)\n", res.Verdict, res.Bump)
	section := func(title string, lines []string, mark string) {
		if len(lines) == 0 {
			return
		}
		_, _ = fmt.Fprintf(w, "\n%s (%d):\n", title, len(lines))
		for _, l := range lines {
			_, _ = fmt.Fprintf(w, "  %s %s\n", mark, l)
		}
	}
	section("added constants", res.Added, "+")
	section("removed constants — compile errors for consumers", res.Removed, "-")
	section("changed constants — same name, other value", res.Changed, "~")
	section("removed data facts", res.RemovedData, "-")
	section("tightened or changed data facts — payloads valid before may be refused", res.ChangedData, "~")
	if res.Verdict == "additive" && len(res.Added) == 0 {
		_, _ = fmt.Fprintln(w, "\nno constant changed; tables changed (new keys, defaults, relations)")
	}
}

// load computes the constants script/gen declares from dir.
func load(dir string) (constants, error) {
	out := constants{}
	add := func(typeName string, values []string) error {
		list, err := vocab.Constants(typeName, values)
		if err != nil {
			return fmt.Errorf("%s: %w", dir, err)
		}
		for _, c := range list {
			out[c.Name] = c.Value
		}
		return nil
	}

	var mqtt struct {
		SupportedComponents []string `json:"supported_components"`
	}
	if err := readJSON(filepath.Join(dir, "mqtt.json"), &mqtt); err != nil {
		return nil, err
	}
	if err := add(vocab.PlatformType, mqtt.SupportedComponents); err != nil {
		return nil, err
	}

	enums := map[string][]string{}
	if err := readJSON(filepath.Join(dir, "enums.json"), &enums); err != nil {
		return nil, err
	}
	for _, v := range vocab.List {
		// A vocabulary missing here makes script/gen fail; for the diff it is
		// simply a type whose constants are all gone.
		if err := add(v.Name, enums[v.Key]); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// facts collects the breaking data-only differences of one comparison.
type facts struct {
	removed []string // a fact of the old catalog the new one lacks
	changed []string // a constraint the new catalog tightens, or a fact it changes

	// classes holds the members of each vocabulary (by its key in enums.json)
	// that the old catalog knows.
	classes map[string][]string
}

// constraintTables maps each table that lists what a class allows to the
// vocabulary of its classes.
var constraintTables = map[string]string{
	"sensor.json: device_class_units":                   "sensor_device_class",
	"sensor.json: state_class_units":                    "sensor_state_class",
	"relations.json: number_device_class_units":         "number_device_class",
	"relations.json: sensor_device_class_state_classes": "sensor_device_class",
}

// isFactTable reports whether the scalars below path are facts, not defaults,
// icons or precisions.
func isFactTable(path string) bool {
	file, rest, _ := strings.Cut(path, ": ")
	table, _, _ := strings.Cut(rest, ".")
	return file == "features.json" || table == "ambiguous_units" || table == "abbreviations" || strings.HasSuffix(table, "_abbreviations")
}

// dataFacts lists the data-only facts of oldDir that newDir no longer holds
// and the constraints it tightens, one line per fact, each list sorted. A
// vanished key is reported once, not with everything under it.
func dataFacts(oldDir, newDir string) (removed, changed []string, err error) {
	oldNames, err := catalogFiles(oldDir)
	if err != nil {
		return nil, nil, err
	}
	newNames, err := catalogFiles(newDir)
	if err != nil {
		return nil, nil, err
	}
	f := &facts{removed: []string{}, changed: []string{}, classes: map[string][]string{}}
	if slices.Contains(oldNames, "enums.json") {
		if err := readJSON(filepath.Join(oldDir, "enums.json"), &f.classes); err != nil {
			return nil, nil, err
		}
	}
	for _, name := range oldNames {
		if !slices.Contains(newNames, name) {
			f.removed = append(f.removed, name+": file removed")
			continue
		}
		var a, b any
		if err := readJSON(filepath.Join(oldDir, name), &a); err != nil {
			return nil, nil, err
		}
		if err := readJSON(filepath.Join(newDir, name), &b); err != nil {
			return nil, nil, err
		}
		walk(name+":", a, b, f)
	}
	sort.Strings(f.removed)
	sort.Strings(f.changed)
	return f.removed, f.changed, nil
}

// isGroupList reports whether k names a list of key groups of which a payload
// must carry at least one ("device_discovery_required_one_of").
func isGroupList(k string) bool {
	return k == "required_one_of" || strings.HasSuffix(k, "_required_one_of")
}

// isKeyConstraint reports whether k names a constraint a schema key may
// carry: a value whitelist, a type, an exclusive or inclusive group.
func isKeyConstraint(k string) bool {
	return k == "allowed" || k == "type" || k == "exclusive" || k == "inclusive"
}

// isEmptyList reports whether v is a list without members: a group list that
// demands nothing, the same as no list at all.
func isEmptyList(v any) bool {
	l, ok := v.([]any)
	return ok && len(l) == 0
}

// isSchemaKey reports whether m is a schema key's description: the one object
// shape carrying a `required` flag.
func isSchemaKey(m map[string]any) bool {
	_, ok := m["required"].(bool)
	return ok
}

func asJSON(v any) string {
	raw, _ := json.Marshal(v)
	return string(raw)
}

// constraint classifies key k of the objects av and bv, both present, when it
// is a constraint rather than a fact to walk into. It reports whether it
// handled k.
func constraint(sub, k string, av, bv map[string]any, f *facts) bool {
	a, b := av[k], bv[k]
	switch {
	case isGroupList(k):
	case k == "discriminator":
		if _, isStr := a.(string); !isStr {
			return false
		}
	case k == "type" || k == "exclusive" || k == "inclusive":
		if _, isStr := a.(string); !isStr || !isSchemaKey(av) {
			return false
		}
	default:
		return false
	}
	// A group list emptied demands nothing any more: a loosening.
	if !reflect.DeepEqual(a, b) && (!isGroupList(k) || !isEmptyList(b)) {
		f.changed = append(f.changed, fmt.Sprintf("%s changed %s -> %s", sub, asJSON(a), asJSON(b)))
	}
	return true
}

// added classifies key k, present in bv only, of an object that existed
// before: a new demand on payloads that were valid is breaking, anything else
// is new data. An object that recorded no key before constrained nothing, so
// its first keys are new data even when required; an empty group list
// demands nothing.
func added(sub, k string, av, bv map[string]any, f *facts) {
	child := bv[k]
	if len(av) == 0 {
		return
	}
	switch {
	case isGroupList(k):
		if isEmptyList(child) {
			return
		}
	case k != "type" && isKeyConstraint(k) && isSchemaKey(av):
	default:
		if m, ok := child.(map[string]any); ok && m["required"] == true {
			f.changed = append(f.changed, sub+" added as required")
		}
		return
	}
	f.changed = append(f.changed, fmt.Sprintf("%s added %s", sub, asJSON(child)))
}

// walk records every fact of a that b lacks, and every constraint b tightens.
// Facts are object keys, members of scalar lists, and the value of a
// `required` flag; other scalar values may change freely, except the
// constraints [constraint] names and the tables [isFactTable] names.
func walk(path string, a, b any, f *facts) {
	switch av := a.(type) {
	case map[string]any:
		bv, ok := b.(map[string]any)
		if !ok {
			f.removed = append(f.removed, path+" object replaced")
			return
		}
		join := func(k string) string {
			// A key is data from the extraction: one carrying a control
			// character is quoted, so it cannot add lines to the report.
			if strings.ContainsFunc(k, unicode.IsControl) {
				k = strconv.Quote(k)
			}
			if strings.HasSuffix(path, ":") {
				return path + " " + k
			}
			return path + "." + k
		}
		for _, k := range sortedKeys(av) {
			sub := join(k)
			bChild, ok := bv[k]
			if !ok {
				// A vanished constraint only loosens the schema.
				if isGroupList(k) || (isKeyConstraint(k) && isSchemaKey(av)) {
					continue
				}
				f.removed = append(f.removed, sub+" removed")
				continue
			}
			if k == "required" {
				if ab, isBool := av[k].(bool); isBool && av[k] != bChild {
					f.removed = append(f.removed, fmt.Sprintf("%s flipped %t -> %v", sub, ab, bChild))
					continue
				}
			}
			if constraint(sub, k, av, bv, f) {
				continue
			}
			walk(sub, av[k], bChild, f)
		}
		for _, k := range sortedKeys(bv) {
			if _, ok := av[k]; ok {
				continue
			}
			if slices.Contains(f.classes[constraintTables[path]], k) {
				f.changed = append(f.changed, fmt.Sprintf("%s added %s", join(k), asJSON(bv[k])))
				continue
			}
			added(join(k), k, av, bv, f)
		}
	case []any:
		bv, ok := b.([]any)
		if !ok {
			f.removed = append(f.removed, path+" list replaced")
			return
		}
		for i, e := range av {
			switch e.(type) {
			case map[string]any, []any:
				if i >= len(bv) {
					f.removed = append(f.removed, fmt.Sprintf("%s[%d] removed", path, i))
					continue
				}
				walk(fmt.Sprintf("%s[%d]", path, i), e, bv[i], f)
			default:
				if !slices.Contains(bv, e) {
					f.removed = append(f.removed, fmt.Sprintf("%s[] %s removed", path, asJSON(e)))
				}
			}
		}
	default:
		// A scalar may change (defaults, icons, precision), unless it is a
		// fact; see the package comment. A scalar replaced by a container is
		// still a scalar gone.
		switch b.(type) {
		case map[string]any, []any:
			f.removed = append(f.removed, path+" value replaced")
		default:
			if a != b && isFactTable(path) {
				f.changed = append(f.changed, fmt.Sprintf("%s changed %s -> %s", path, asJSON(a), asJSON(b)))
			}
		}
	}
}

func sortedKeys(m map[string]any) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// treesDiffer reports whether any catalog file changed, ignoring snapshot.json:
// that file records the Home Assistant version and therefore differs on every
// single release, which would make every run look like a change.
func treesDiffer(oldDir, newDir string) (bool, error) {
	names, err := catalogFiles(newDir)
	if err != nil {
		return false, err
	}
	oldNames, err := catalogFiles(oldDir)
	if err != nil {
		return false, err
	}
	if !slices.Equal(names, oldNames) {
		return true, nil
	}
	for _, name := range names {
		a, err := os.ReadFile(filepath.Join(oldDir, name)) // #nosec G304 -- names come from the catalog directory listing.
		if err != nil {
			return false, err
		}
		b, err := os.ReadFile(filepath.Join(newDir, name)) // #nosec G304 -- as above.
		if err != nil {
			return false, err
		}
		if !bytes.Equal(a, b) {
			return true, nil
		}
	}
	return false, nil
}

func catalogFiles(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || !strings.HasSuffix(name, ".json") || name == "snapshot.json" {
			continue
		}
		out = append(out, name)
	}
	sort.Strings(out)
	return out, nil
}

func readJSON(path string, into any) error {
	raw, err := os.ReadFile(path) // #nosec G304 -- build-time tool; path comes from a developer-supplied flag.
	if err != nil {
		return err
	}
	if err := json.Unmarshal(raw, into); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	return nil
}
