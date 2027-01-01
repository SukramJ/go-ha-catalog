// SPDX-License-Identifier: MIT
// Copyright (C) 2026 The go-ha-catalog Authors. Portions derived from Home Assistant Core, Copyright The Home Assistant Authors, Apache-2.0.

package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// write lays down a minimal catalog directory: the two files hadiff reads for
// constants, plus one it must treat as data.
func write(t *testing.T, platforms []string, enums map[string][]string, extra string) string {
	t.Helper()
	dir := t.TempDir()

	mqtt := map[string]any{"supported_components": platforms}
	for name, payload := range map[string]any{
		"mqtt.json":     mqtt,
		"enums.json":    enums,
		"snapshot.json": map[string]string{"version": "2026.9.1", "ref": "x"},
	} {
		raw, err := json.Marshal(payload)
		if err != nil {
			t.Fatalf("marshal %s: %v", name, err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), raw, 0o600); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
	}
	writeFile(t, dir, "relations.json", extra)
	return dir
}

func writeFile(t *testing.T, dir, name, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
		t.Fatalf("write %s: %v", name, err)
	}
}

func classify(t *testing.T, oldDir, newDir string) result {
	t.Helper()
	res, _, err := compare(oldDir, newDir)
	if err != nil {
		t.Fatalf("compare: %v", err)
	}
	return res
}

func wantVerdict(t *testing.T, res result, verdict, bump string) {
	t.Helper()
	if res.Verdict != verdict || res.Bump != bump {
		t.Errorf("verdict = %s/%s, want %s/%s (result %+v)", res.Verdict, res.Bump, verdict, bump, res)
	}
}

// TestIdenticalSnapshots is the case that must produce no release at all: a
// patch release of Home Assistant may leave the vocabulary as it is
// (2026.12.1 to 2026.12.3 did), and a tag for each of them is the noise the
// diff exists to prevent.
func TestIdenticalSnapshots(t *testing.T) {
	enums := map[string][]string{"sensor_device_class": {"energy", "power"}}
	a := write(t, []string{"sensor", "switch"}, enums, `{"k":1}`)
	b := write(t, []string{"sensor", "switch"}, enums, `{"k":1}`)

	res := classify(t, a, b)
	wantVerdict(t, res, "identical", "none")
	if res.DataChanged {
		t.Error("identical snapshots reported a data change")
	}
}

// TestCommittedCatalogIsIdenticalToItself runs the real data/ through both
// sides: no collision in the committed vocabularies, and no spurious fact.
func TestCommittedCatalogIsIdenticalToItself(t *testing.T) {
	data := filepath.Join("..", "..", "data")
	wantVerdict(t, classify(t, data, data), "identical", "none")
}

// TestRemovedConstantIsBreaking: a value that became a Go constant is gone,
// which is a compile error in a consumer that uses it.
func TestRemovedConstantIsBreaking(t *testing.T) {
	a := write(t, []string{"sensor", "switch"},
		map[string][]string{"sensor_device_class": {"energy", "power"}}, `{}`)
	b := write(t, []string{"sensor"},
		map[string][]string{"sensor_device_class": {"power"}}, `{}`)

	res := classify(t, a, b)
	wantVerdict(t, res, "breaking", "major")
	for _, want := range []string{`PlatformSwitch = "switch"`, `SensorDeviceClassEnergy = "energy"`} {
		if !slices.Contains(res.Removed, want) {
			t.Errorf("removed = %v, want it to contain %q", res.Removed, want)
		}
	}
}

// TestChangedConstantIsBreaking pins a changed value: "heat_cool"
// replaced by "heat-cool" keeps the name HVACModeHeatCool but changes its value
// and what Valid accepts. Compared by raw value this looked like one removal
// and one addition; compared by generated constant it is a change, and a
// change is breaking.
func TestChangedConstantIsBreaking(t *testing.T) {
	a := write(t, []string{"climate"}, map[string][]string{"hvac_mode": {"heat_cool", "off"}}, `{}`)
	b := write(t, []string{"climate"}, map[string][]string{"hvac_mode": {"heat-cool", "off"}}, `{}`)

	res := classify(t, a, b)
	wantVerdict(t, res, "breaking", "major")
	if want := `HVACModeHeatCool: "heat_cool" -> "heat-cool"`; !slices.Equal(res.Changed, []string{want}) {
		t.Errorf("changed = %v, want [%s]", res.Changed, want)
	}
}

// TestCollisionIsAnError: a catalog in which two values share an identifier is
// one script/gen refuses, so hadiff refuses it too rather than pick a value.
func TestCollisionIsAnError(t *testing.T) {
	a := write(t, []string{"climate"}, map[string][]string{"hvac_mode": {"heat_cool"}}, `{}`)
	b := write(t, []string{"climate"}, map[string][]string{"hvac_mode": {"heat_cool", "heat-cool"}}, `{}`)

	if _, code, err := compare(a, b); err == nil || code != exitError {
		t.Errorf("compare = %d, %v; want exit %d and an error", code, err, exitError)
	}
}

// TestAddedConstantIsAdditive covers the common case: Home Assistant grows a
// device class, nothing disappears.
func TestAddedConstantIsAdditive(t *testing.T) {
	a := write(t, []string{"sensor"},
		map[string][]string{"sensor_device_class": {"power"}}, `{}`)
	b := write(t, []string{"sensor", "valve"},
		map[string][]string{"sensor_device_class": {"power", "energy"}}, `{}`)

	res := classify(t, a, b)
	wantVerdict(t, res, "additive", "minor")
	for _, want := range []string{`PlatformValve = "valve"`, `SensorDeviceClassEnergy = "energy"`} {
		if !slices.Contains(res.Added, want) {
			t.Errorf("added = %v, want it to contain %q", res.Added, want)
		}
	}
}

// TestTableChangeWithoutVocabularyChange: a scalar moved but no fact
// disappeared. That still warrants a release — and it is not breaking.
func TestTableChangeWithoutVocabularyChange(t *testing.T) {
	enums := map[string][]string{"sensor_device_class": {"power"}}
	a := write(t, []string{"sensor"}, enums, `{"precision":1,"schema":{"k":{"default":1,"required":false}}}`)
	b := write(t, []string{"sensor"}, enums, `{"precision":2,"schema":{"k":{"default":2,"required":false},"new":{}}}`)

	res := classify(t, a, b)
	wantVerdict(t, res, "additive", "minor")
	if !res.DataChanged {
		t.Error("table change went unnoticed — the release would be skipped")
	}
}

// TestRemovedSchemaKeyIsBreaking: a discovery-schema key that vanished no
// longer has an effect in a payload
// (2026.12.3:components/mqtt/sensor.py:168-169), without any Go constant
// changing.
func TestRemovedSchemaKeyIsBreaking(t *testing.T) {
	enums := map[string][]string{}
	a := write(t, nil, enums, `{"schema":{"sensor":{"keys":{"state_topic":{},"expire_after":{}}}}}`)
	b := write(t, nil, enums, `{"schema":{"sensor":{"keys":{"state_topic":{}}}}}`)

	res := classify(t, a, b)
	wantVerdict(t, res, "breaking", "major")
	if want := "relations.json: schema.sensor.keys.expire_after removed"; !slices.Equal(res.RemovedData, []string{want}) {
		t.Errorf("removed_data = %v, want [%s]", res.RemovedData, want)
	}
}

// TestRequiredFlipIsBreaking is the 2026.11 device-bundle case: `components`
// went from required to optional. Either direction changes what Home
// Assistant accepts.
func TestRequiredFlipIsBreaking(t *testing.T) {
	enums := map[string][]string{}
	a := write(t, nil, enums, `{"device":{"components":{"required":true}}}`)
	b := write(t, nil, enums, `{"device":{"components":{"required":false}}}`)

	res := classify(t, a, b)
	wantVerdict(t, res, "breaking", "major")
	if want := "relations.json: device.components.required flipped true -> false"; !slices.Equal(res.RemovedData, []string{want}) {
		t.Errorf("removed_data = %v, want [%s]", res.RemovedData, want)
	}
	wantVerdict(t, classify(t, b, a), "breaking", "major")
}

// wantChanged checks the breaking data changes that are not removals.
func wantChanged(t *testing.T, res result, want ...string) {
	t.Helper()
	wantVerdict(t, res, "breaking", "major")
	if !slices.Equal(res.ChangedData, want) {
		t.Errorf("changed_data = %q, want %q", res.ChangedData, want)
	}
}

// TestKeyAddedAsRequiredIsBreaking is the mirror of the required flip: every
// payload valid yesterday lacks the new key and is refused today. A new
// optional key stays additive.
func TestKeyAddedAsRequiredIsBreaking(t *testing.T) {
	enums := map[string][]string{}
	a := write(t, nil, enums, `{"platforms":{"sensor":{"keys":{"state_topic":{"required":true}}}}}`)
	b := write(t, nil, enums, `{"platforms":{"sensor":{"keys":{"state_topic":{"required":true},"unit":{"required":false},"name":{"required":true}}}}}`)

	wantChanged(t, classify(t, a, b), "relations.json: platforms.sensor.keys.name added as required")
	// A whole new platform is new data, not a new demand on existing payloads.
	c := write(t, nil, enums, `{"platforms":{"sensor":{"keys":{"state_topic":{"required":true}}},"siren":{"keys":{"command_topic":{"required":true}}}}}`)
	wantVerdict(t, classify(t, a, c), "additive", "minor")
}

// TestNewConstraintIsBreaking: a value whitelist appearing on a key, a changed
// type, and a changed discriminator each refuse payloads that passed before.
// A wider whitelist and a type where none was recorded stay additive.
func TestNewConstraintIsBreaking(t *testing.T) {
	enums := map[string][]string{}
	a := write(t, nil, enums, `{"p":{"discriminator":"device_class","variants":{},"keys":{"mode":{"required":false},"step":{"required":false,"type":"int"},"q":{"required":false,"allowed":["0","1"]},"r":{"required":false}}}}`)
	b := write(t, nil, enums, `{"p":{"discriminator":"schema","variants":{},"keys":{"mode":{"required":false,"allowed":["auto","box"]},"step":{"required":false,"type":"float"},"q":{"required":false,"allowed":["0","1","2"]},"r":{"required":false,"type":"str"}}}}`)

	wantChanged(t, classify(t, a, b),
		`relations.json: p.discriminator changed "device_class" -> "schema"`,
		`relations.json: p.keys.mode.allowed added ["auto","box"]`,
		`relations.json: p.keys.step.type changed "int" -> "float"`,
	)
}

// TestConstraintGroupsAreBreaking pins the shapes the schema tables carry for
// Home Assistant's Exclusive/Inclusive markers and the bundle's one-of rule:
// `"exclusive": "<group>"` and `"inclusive": "<group>"` on a schema key, and a
// `*required_one_of` list of key groups. Each appearing or changing refuses
// payloads that passed before. An exclusive or inclusive group vanishing
// only loosens what Home Assistant accepts and is additive.
func TestConstraintGroupsAreBreaking(t *testing.T) {
	enums := map[string][]string{}
	a := write(t, nil, enums, `{"device_discovery_required_one_of":[["components"]],"keys":{"availability":{"required":false},"availability_topic":{"required":false},"preset_modes":{"required":false,"inclusive":"preset"}}}`)
	b := write(t, nil, enums, `{"device_discovery_required_one_of":[["child_devices","components"]],"bundle_required_one_of":[["a","b"]],"keys":{"availability":{"required":false,"exclusive":"availability"},"availability_topic":{"required":false,"exclusive":"availability"},"preset_modes":{"required":false,"inclusive":"presets"}}}`)

	wantChanged(t, classify(t, a, b),
		`relations.json: bundle_required_one_of added [["a","b"]]`,
		`relations.json: device_discovery_required_one_of changed [["components"]] -> [["child_devices","components"]]`,
		`relations.json: keys.availability.exclusive added "availability"`,
		`relations.json: keys.availability_topic.exclusive added "availability"`,
		`relations.json: keys.preset_modes.inclusive changed "preset" -> "presets"`,
	)
	c := write(t, nil, enums, `{"keys":{"availability":{"required":false,"exclusive":"availability"},"preset_modes":{"required":false,"inclusive":"preset"}}}`)
	d := write(t, nil, enums, `{"keys":{"availability":{"required":false},"preset_modes":{"required":false}}}`)
	wantVerdict(t, classify(t, c, d), "additive", "minor")
}

// TestEmptyGroupListIsNoConstraint: an empty `*required_one_of` list demands
// nothing, so it appearing or vanishing is no tightening. Filling one is.
func TestEmptyGroupListIsNoConstraint(t *testing.T) {
	enums := map[string][]string{}
	a := write(t, nil, enums, `{"keys":{"name":{"required":false}}}`)
	b := write(t, nil, enums, `{"device_discovery_required_one_of":[],"keys":{"name":{"required":false}}}`)
	c := write(t, nil, enums, `{"device_discovery_required_one_of":[["components"]],"keys":{"name":{"required":false}}}`)

	wantVerdict(t, classify(t, a, b), "additive", "minor")
	wantVerdict(t, classify(t, b, a), "additive", "minor")
	wantChanged(t, classify(t, b, c), `relations.json: device_discovery_required_one_of changed [] -> [["components"]]`)
}

// TestRequiredKeyInAFormerlyEmptyObjectIsAdditive: an object that recorded no
// key before (the 2026.11 `child_device_discovery_schema`, filled once
// `child_devices` exists) constrained no payload, so its first keys are new
// data even when they are required. A required key added beside existing
// ones stays breaking (TestKeyAddedAsRequiredIsBreaking).
func TestRequiredKeyInAFormerlyEmptyObjectIsAdditive(t *testing.T) {
	enums := map[string][]string{}
	a := write(t, nil, enums, `{"child_device_discovery_schema":{}}`)
	b := write(t, nil, enums, `{"child_device_discovery_schema":{"components":{"required":true},"identifiers":{"required":true}}}`)

	wantVerdict(t, classify(t, a, b), "additive", "minor")
}

// TestVanishedConstraintIsAdditive: a constraint that disappears only
// loosens what Home Assistant accepts — an `allowed` whitelist, a `type`, an
// exclusive or inclusive group on a schema key, a `*required_one_of` list
// gone or emptied. The key itself stays, so no fact a consumer relies on is
// gone.
func TestVanishedConstraintIsAdditive(t *testing.T) {
	enums := map[string][]string{}
	a := write(t, nil, enums, `{"device_discovery_required_one_of":[["components"]],"bundle_required_one_of":[["a","b"]],"keys":{"mode":{"required":false,"allowed":["auto","box"]},"step":{"required":false,"type":"int"},"x":{"required":false,"exclusive":"g"}}}`)
	b := write(t, nil, enums, `{"bundle_required_one_of":[],"keys":{"mode":{"required":false},"step":{"required":false},"x":{"required":false}}}`)

	wantVerdict(t, classify(t, a, b), "additive", "minor")
}

// TestRemovedUnitIsBreaking: a unit gone from a device class's list, or an
// ambiguous-unit rewrite gone, is a fact consumers validate against.
func TestRemovedUnitIsBreaking(t *testing.T) {
	enums := map[string][]string{}
	a := write(t, nil, enums, `{"units":{"power":["W","kW"]},"ambiguous_units":{"µg/m³":"μg/m³"}}`)
	b := write(t, nil, enums, `{"units":{"power":["kW","MW"]},"ambiguous_units":{}}`)

	res := classify(t, a, b)
	wantVerdict(t, res, "breaking", "major")
	want := []string{
		"relations.json: ambiguous_units.µg/m³ removed",
		`relations.json: units.power[] "W" removed`,
	}
	if !slices.Equal(res.RemovedData, want) {
		t.Errorf("removed_data = %q, want %q", res.RemovedData, want)
	}
}

// TestRemovedTableIsBreaking: a whole catalog file gone.
func TestRemovedTableIsBreaking(t *testing.T) {
	enums := map[string][]string{}
	a := write(t, nil, enums, `{}`)
	b := write(t, nil, enums, `{}`)
	writeFile(t, a, "icons.json", `{}`)

	res := classify(t, a, b)
	wantVerdict(t, res, "breaking", "major")
	if !slices.Equal(res.RemovedData, []string{"icons.json: file removed"}) {
		t.Errorf("removed_data = %v", res.RemovedData)
	}
}

// TestAddedTableIsAChange covers treesDiffer's file-set branch: a table that
// appears is a data change even though no common file differs.
func TestAddedTableIsAChange(t *testing.T) {
	enums := map[string][]string{}
	a := write(t, nil, enums, `{}`)
	b := write(t, nil, enums, `{}`)
	writeFile(t, b, "icons.json", `{}`)

	changed, err := treesDiffer(a, b)
	if err != nil || !changed {
		t.Errorf("treesDiffer = %v, %v; want true", changed, err)
	}
	wantVerdict(t, classify(t, a, b), "additive", "minor")
}

// TestSnapshotJSONIsIgnored guards the one exclusion: snapshot.json records the
// Home Assistant version and so differs on every single release. Counting it
// would make every run look like a change and defeat the whole diff.
func TestSnapshotJSONIsIgnored(t *testing.T) {
	enums := map[string][]string{"sensor_device_class": {"power"}}
	a := write(t, []string{"sensor"}, enums, `{}`)
	b := write(t, []string{"sensor"}, enums, `{}`)
	writeFile(t, b, "snapshot.json", `{"version":"2026.10.0","ref":"y"}`)

	if res := classify(t, a, b); res.DataChanged {
		t.Error("a snapshot.json-only difference counted as a catalog change")
	}
}

// runJSON calls run with -format json and decodes what the workflows read.
func runJSON(t *testing.T, oldDir, newDir string) (code int, out map[string]any) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	code = run([]string{"-old", oldDir, "-new", newDir, "-format", "json"}, &stdout, &stderr)
	if err := json.Unmarshal(stdout.Bytes(), &out); err != nil {
		t.Fatalf("stdout is not JSON (exit %d, stderr %q): %v", code, stderr.String(), err)
	}
	return code, out
}

// TestRunExitCodesAndJSON pins the contract both release workflows read: the
// exit code per verdict and the JSON fields, with bump one of none, minor,
// major.
func TestRunExitCodesAndJSON(t *testing.T) {
	base := write(t, []string{"sensor"}, map[string][]string{"sensor_device_class": {"power"}}, `{"k":[1]}`)
	same := write(t, []string{"sensor"}, map[string][]string{"sensor_device_class": {"power"}}, `{"k":[1]}`)
	grown := write(t, []string{"sensor"}, map[string][]string{"sensor_device_class": {"power", "energy"}}, `{"k":[1]}`)
	shrunk := write(t, []string{"sensor"}, map[string][]string{"sensor_device_class": {"power"}}, `{"k":[]}`)

	for _, c := range []struct {
		newDir        string
		code          int
		verdict, bump string
	}{
		{same, exitIdentical, "identical", "none"},
		{grown, exitAdditive, "additive", "minor"},
		{shrunk, exitBreaking, "breaking", "major"},
	} {
		code, out := runJSON(t, base, c.newDir)
		if code != c.code || out["verdict"] != c.verdict || out["bump"] != c.bump {
			t.Errorf("run = %d %v/%v, want %d %s/%s", code, out["verdict"], out["bump"], c.code, c.verdict, c.bump)
		}
		keys := make([]string, 0, len(out))
		for k := range out {
			keys = append(keys, k)
		}
		slices.Sort(keys)
		want := []string{"added", "bump", "changed", "changed_data", "data_changed", "removed", "removed_data", "verdict"}
		if !slices.Equal(keys, want) {
			t.Errorf("JSON keys = %v, want %v", keys, want)
		}
		for _, k := range []string{"added", "removed", "changed", "removed_data", "changed_data"} {
			if _, ok := out[k].([]any); !ok {
				t.Errorf("%s = %#v, want a list (never null)", k, out[k])
			}
		}
	}
}

// TestRunErrorsExitThreeWithoutJSON: a usage or read error is exit 3 and
// leaves stdout empty, so a workflow cannot read a verdict from it.
func TestRunErrorsExitThreeWithoutJSON(t *testing.T) {
	dir := write(t, nil, map[string][]string{}, `{}`)
	for _, args := range [][]string{
		{"-old", dir},
		{"-old", dir, "-new", dir, "-format", "yaml"},
		{"-old", dir, "-new", filepath.Join(dir, "missing"), "-format", "json"},
		{"-bogus"},
	} {
		var stdout, stderr bytes.Buffer
		if code := run(args, &stdout, &stderr); code != exitError || stdout.Len() != 0 {
			t.Errorf("run(%q) = %d, stdout %q; want %d and nothing", args, code, stdout.String(), exitError)
		}
	}
	writeFile(t, dir, "enums.json", `{`)
	var stdout, stderr bytes.Buffer
	if code := run([]string{"-old", dir, "-new", dir}, &stdout, &stderr); code != exitError || !strings.Contains(stderr.String(), "enums.json") {
		t.Errorf("broken enums.json: exit %d, stderr %q", code, stderr.String())
	}
}

// TestRunTextNamesTheChange: the text form rides in the PR body and the tag
// annotation.
func TestRunTextNamesTheChange(t *testing.T) {
	a := write(t, []string{"climate"}, map[string][]string{"hvac_mode": {"heat_cool"}}, `{}`)
	b := write(t, []string{"climate"}, map[string][]string{"hvac_mode": {"heat-cool"}}, `{}`)
	var stdout, stderr bytes.Buffer
	code := run([]string{"-old", a, "-new", b}, &stdout, &stderr)
	if code != exitBreaking || !strings.Contains(stdout.String(), "verdict: breaking (bump: major)") ||
		!strings.Contains(stdout.String(), `~ HVACModeHeatCool: "heat_cool" -> "heat-cool"`) {
		t.Errorf("exit %d, text:\n%s", code, stdout.String())
	}
}

// TestKeyNamesCannotForgeReportLines: a key name from the
// extraction is data, so a newline in it must not start a new report line.
func TestKeyNamesCannotForgeReportLines(t *testing.T) {
	var f facts
	walk("mqtt.json:", map[string]any{"a": map[string]any{"x\n\nFiles changed": "v"}}, map[string]any{"a": map[string]any{}}, &f)
	for _, line := range append(f.removed, f.changed...) {
		if strings.Contains(line, "\n") {
			t.Errorf("report line carries a raw newline: %q", line)
		}
	}
	if len(f.removed)+len(f.changed) == 0 {
		t.Fatal("the vanished key was not reported")
	}
}

// The first entry of a class that existed constrains what was free; that of a
// new class is an addition.
func TestFirstConstraintOnAClassIsBreaking(t *testing.T) {
	tables := map[string][2]string{ // vocabulary -> file, table
		"number_device_class": {"relations.json", "number_device_class_units"},
		"sensor_device_class": {"sensor.json", "device_class_units"},
		"sensor_state_class":  {"sensor.json", "state_class_units"},
	}
	for vocabulary, at := range tables {
		t.Run(vocabulary, func(t *testing.T) {
			oldDir := write(t, nil, map[string][]string{vocabulary: {"power", "monetary"}}, "{}")
			newDir := write(t, nil, map[string][]string{vocabulary: {"power", "monetary", "fresh"}}, "{}")
			writeFile(t, oldDir, at[0], `{"`+at[1]+`":{"power":["W"]}}`)
			writeFile(t, newDir, at[0], `{"`+at[1]+`":{"power":["W"],"fresh":["x"]}}`)
			wantVerdict(t, classify(t, oldDir, newDir), "additive", "minor")
			writeFile(t, newDir, at[0], `{"`+at[1]+`":{"power":["W"],"monetary":["EUR"]}}`)
			res := classify(t, oldDir, newDir)
			wantVerdict(t, res, "breaking", "major")
			if want := at[0] + ": " + at[1] + `.monetary added ["EUR"]`; !slices.Equal(res.ChangedData, []string{want}) {
				t.Errorf("changed data %q, want %q", res.ChangedData, want)
			}
		})
	}
}

func TestChangedScalarFactIsBreaking(t *testing.T) {
	for file, contents := range map[string][2]string{
		"features.json":  {`{"cover":{"OPEN":1}}`, `{"cover":{"OPEN":2}}`},
		"sensor.json":    {`{"device_abbreviations":{"cu":"a"}}`, `{"device_abbreviations":{"cu":"b"}}`},
		"relations.json": {`{"ambiguous_units":{"VAr":"var"}}`, `{"ambiguous_units":{"VAr":"x"}}`},
	} {
		t.Run(file, func(t *testing.T) {
			oldDir, newDir := write(t, nil, nil, "{}"), write(t, nil, nil, "{}")
			writeFile(t, oldDir, file, contents[0])
			writeFile(t, newDir, file, contents[1])
			res := classify(t, oldDir, newDir)
			wantVerdict(t, res, "breaking", "major")
			if len(res.ChangedData) != 1 {
				t.Errorf("changed data %q", res.ChangedData)
			}
		})
	}
}

// Each vocabulary a constraint table names is one of the catalog's.
func TestConstraintTablesNameTheirVocabulary(t *testing.T) {
	enums := map[string][]string{}
	if err := readJSON("../../data/enums.json", &enums); err != nil {
		t.Fatal(err)
	}
	for path, vocabulary := range constraintTables {
		file, table, _ := strings.Cut(path, ": ")
		tables := map[string]any{}
		if err := readJSON(filepath.Join("..", "..", "data", file), &tables); err != nil {
			t.Fatal(err)
		}
		entries, _ := tables[table].(map[string]any)
		if len(entries) == 0 {
			t.Errorf("%s: no such table", path)
		}
		for class := range entries {
			if !slices.Contains(enums[vocabulary], class) {
				t.Errorf("%s: %s is not in %s", path, class, vocabulary)
			}
		}
	}
}
