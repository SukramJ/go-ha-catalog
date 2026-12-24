// SPDX-License-Identifier: MIT
// Copyright (C) 2026 The go-ha-catalog Authors. Portions derived from Home Assistant Core, Copyright The Home Assistant Authors, Apache-2.0.

package hacatalog

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// tableNames reads script/tables.txt, the one list of catalog files that
// script/extract.py writes and the regeneration workflow accepts: adding a
// table means changing that list, and this test follows it.
func tableNames(t *testing.T) []string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("script", "tables.txt"))
	if err != nil {
		t.Fatalf("read the table list: %v", err)
	}
	names := strings.Fields(string(raw))
	if len(names) == 0 {
		t.Fatal("script/tables.txt lists no table")
	}
	return names
}

// TestSnapshotCarriesEveryTable pins the artifact set. A missing file means the
// extractor silently skipped a stage — the failure mode this catalog exists to
// prevent, since a consumer would then validate against an empty table and
// accept anything.
func TestSnapshotCarriesEveryTable(t *testing.T) {
	for _, name := range tableNames(t) {
		raw, err := ReadFile(name)
		if err != nil {
			t.Errorf("ReadFile(%q): %v", name, err)
			continue
		}
		if len(raw) == 0 {
			t.Errorf("ReadFile(%q): empty", name)
		}
	}
}

// TestReadDirAndFSShowTheSameFiles pins the two listing accessors against
// ReadFile: ReadDir names exactly the files of script/tables.txt, and FS serves
// them under "data/" with the same bytes.
func TestReadDirAndFSShowTheSameFiles(t *testing.T) {
	entries, err := ReadDir()
	if err != nil {
		t.Fatalf("ReadDir: %v", err)
	}
	listed := make([]string, 0, len(entries))
	for _, e := range entries {
		listed = append(listed, e.Name())
	}
	want := tableNames(t)
	slices.Sort(want)
	if !slices.Equal(listed, want) {
		t.Errorf("ReadDir lists %q, want exactly script/tables.txt %q", listed, want)
	}
	for _, e := range entries {
		want, err := ReadFile(e.Name())
		if err != nil {
			t.Errorf("ReadFile(%q) of a listed file: %v", e.Name(), err)
			continue
		}
		got, err := fs.ReadFile(FS(), "data/"+e.Name())
		if err != nil || !bytes.Equal(got, want) {
			t.Errorf("FS serves data/%s as %d bytes (%v), ReadFile as %d", e.Name(), len(got), err, len(want))
		}
	}
}

// TestEveryTableDecodesWithoutLoss decodes each table into its accessor's type
// with unknown fields refused: encoding/json drops a field the Go type lacks,
// so a new upstream field would otherwise vanish from every Load* result while
// staying reachable only through ReadFile.
func TestEveryTableDecodesWithoutLoss(t *testing.T) {
	strict := func(name string, into any) {
		t.Helper()
		raw, err := ReadFile(name)
		if err != nil {
			t.Fatalf("ReadFile(%q): %v", name, err)
		}
		dec := json.NewDecoder(bytes.NewReader(raw))
		dec.DisallowUnknownFields()
		if err := dec.Decode(into); err != nil {
			t.Errorf("%s does not fit its Go type: %v", name, err)
		}
	}
	strict("mqtt.json", new(MQTT))
	strict("relations.json", new(Relations))
	strict("units.json", new(Units))
	strict("sensor.json", new(Sensor))
	strict("device_classes.json", new(map[string][]string))
	strict("icons.json", new(map[string]map[string]Icon))
	strict("features.json", new(map[string]map[string]int))
	strict("enums.json", new(map[string][]string))
}

// TestEveryPlatformHasASchema is the completeness check that matters: a
// platform present in SupportedComponents but missing from Platforms would let
// a consumer publish an unvalidated component.
func TestEveryPlatformHasASchema(t *testing.T) {
	mqtt, err := LoadMQTT()
	if err != nil {
		t.Fatalf("LoadMQTT: %v", err)
	}
	if len(mqtt.SupportedComponents) == 0 {
		t.Fatal("SupportedComponents empty")
	}
	for _, component := range mqtt.SupportedComponents {
		schema, ok := mqtt.Platforms[component]
		if !ok {
			t.Errorf("platform %q has no schema", component)
			continue
		}
		switch {
		case len(schema.Keys) > 0:
			// A platform with a handful of keys is a red flag: at 2026.10 the
			// DISCOVERY_SCHEMA of `light` and `infrared` has the discriminator
			// as its only key, and reading that instead of the sub-schemas is
			// a silent extraction bug. device_automation (4 keys) and tag (6)
			// are small by nature — the two supported components outside
			// core's ENTITY_PLATFORMS (2026.10.4:components/mqtt/const.py:388-419)
			// — and one upstream key removal there would trip this alarm for
			// the wrong reason.
			if component == "device_automation" || component == "tag" {
				continue
			}
			if len(schema.Keys) < 4 {
				t.Errorf("platform %q has only %d keys — meta-schema read instead of the real one?",
					component, len(schema.Keys))
			}
		case len(schema.Variants) > 0:
			if schema.Discriminator == "" {
				t.Errorf("platform %q has variants but no discriminator", component)
			}
			for name, variant := range schema.Variants {
				if len(variant.Keys) == 0 {
					t.Errorf("platform %q variant %q has no keys", component, name)
				}
			}
		default:
			t.Errorf("platform %q has neither keys nor variants", component)
		}
	}
}

// TestDispatchingPlatforms pins the two platforms that select a sub-schema
// instead of validating directly. Read by their DISCOVERY_SCHEMA they would
// yield one key each at 2026.10 and look plausible. Both dispatch on `schema`
// (infrared: 2026.10.4:components/mqtt/infrared.py:75-86). Every
// dispatching platform must also agree with itself: the discriminator is a key
// of every variant, required or defaulting to a variant's name, and admits
// every variant's name where it carries a whitelist.
func TestDispatchingPlatforms(t *testing.T) {
	mqtt, err := LoadMQTT()
	if err != nil {
		t.Fatalf("LoadMQTT: %v", err)
	}
	for _, tc := range []struct {
		platform      string
		discriminator string
		variants      []string
	}{
		{"light", "schema", []string{"basic", "json", "template"}},
		{"infrared", "schema", []string{"emitter", "receiver"}},
	} {
		schema, ok := mqtt.Platforms[tc.platform]
		if !ok {
			t.Errorf("no schema for %q", tc.platform)
			continue
		}
		if schema.Discriminator != tc.discriminator {
			t.Errorf("%s discriminator = %q, want %q", tc.platform, schema.Discriminator, tc.discriminator)
		}
		for _, variant := range tc.variants {
			if _, ok := schema.Variants[variant]; !ok {
				t.Errorf("%s missing variant %q", tc.platform, variant)
			}
		}
	}

	for name, schema := range mqtt.Platforms {
		for vn, variant := range schema.Variants {
			key, ok := variant.Keys[schema.Discriminator]
			if !ok {
				t.Errorf("%s/%s has no key %q, its platform's discriminator", name, vn, schema.Discriminator)
				continue
			}
			if _, isVariant := schema.Variants[fmt.Sprint(key.Default)]; !key.Required && !isVariant {
				t.Errorf("%s/%s: discriminator %q is optional with default %v, not a variant", name, vn, schema.Discriminator, key.Default)
			}
			if key.Allowed != nil && !slices.Contains(key.Allowed, vn) {
				t.Errorf("%s/%s: discriminator %q does not admit %q (allowed %q)", name, vn, schema.Discriminator, vn, key.Allowed)
			}
		}
	}
}

// TestDeviceBundleSchema pins the device-based discovery contract — the only
// discovery shape this ecosystem publishes — as a rule, not as flags, so it
// holds on both sides of Home Assistant 2026.11, where `components` turned
// optional beside `child_devices` and "at least one of them" became a
// validator (2026.11.3:components/mqtt/schemas.py:300, :303, :319-328).
func TestDeviceBundleSchema(t *testing.T) {
	mqtt, err := LoadMQTT()
	if err != nil {
		t.Fatalf("LoadMQTT: %v", err)
	}
	bundle := mqtt.DeviceDiscoverySchema
	// `origin` being required is what distinguishes the bundle from the
	// per-entity form, where origin is optional.
	for _, key := range []string{"device", "origin"} {
		if entry, ok := bundle[key]; !ok || !entry.Required {
			t.Errorf("device bundle key %q: present %t, want required", key, ok)
		}
	}

	// A bundle without components must stay invalid: either the key is
	// Required, or a one-of group names it.
	if !bundle["components"].Required {
		named := false
		for _, group := range mqtt.DeviceDiscoveryRequiredOneOf {
			if slices.Contains(group, "components") {
				named = true
			}
		}
		if !named {
			t.Error("components is optional and no DeviceDiscoveryRequiredOneOf group names it — a bundle without components would pass")
		}
	}

	// Every member of every group is a key of its schema and not Required on
	// its own; anything else is a stale declaration.
	groups := func(name string, list [][]string, schemas ...map[string]SchemaKey) {
		for _, group := range list {
			if len(group) < 2 {
				t.Errorf("%s: group %q has fewer than two keys", name, group)
			}
			for _, key := range group {
				for _, schema := range schemas {
					entry, ok := schema[key]
					if !ok {
						t.Errorf("%s: %q is not a key of its schema", name, key)
					} else if entry.Required {
						t.Errorf("%s: %q is Required, so the group says nothing", name, key)
					}
				}
			}
		}
	}
	groups("device_discovery_required_one_of", mqtt.DeviceDiscoveryRequiredOneOf, bundle)
	groups("device_info_required_one_of", mqtt.DeviceInfoRequiredOneOf, mqtt.DeviceInfoSchema, mqtt.BundleDeviceInfoSchema)

	if len(mqtt.EntityPlatforms) == 0 {
		t.Error("EntityPlatforms is empty")
	}
	for _, p := range mqtt.EntityPlatforms {
		if !slices.Contains(mqtt.SupportedComponents, p) {
			t.Errorf("entity platform %q is not a supported component", p)
		}
	}

	if len(mqtt.BundleDeviceInfoSchema) == 0 {
		t.Error("BundleDeviceInfoSchema is empty")
	}
	if _, perEntity := mqtt.DeviceInfoSchema["child_device"]; perEntity {
		if _, inBundle := mqtt.BundleDeviceInfoSchema["child_device"]; inBundle {
			t.Error("the bundle's device block accepts child_device; Home Assistant's does not")
		}
	}
	for _, schema := range []map[string]SchemaKey{mqtt.DeviceInfoSchema, mqtt.BundleDeviceInfoSchema} {
		if _, ok := schema["identifiers"]; !ok {
			t.Error("a device info schema is missing identifiers")
		}
	}
	if _, ok := mqtt.OriginInfoSchema["name"]; !ok {
		t.Error("origin info schema missing name")
	}
}

// TestExclusiveAndInclusiveGroups pins the declarative constraints besides
// Required that core's MQTT schemas carry at 2026.10.4 — Exclusive
// availability (components/mqtt/schemas.py:81-83, :99) and image_topic
// (image.py:67-68), Inclusive preset_modes (fan.py:144-149, climate.py:309-314)
// and available_modes (humidifier.py:123-128) — and that every group named
// anywhere has at least two members in its schema, since a group of one
// constrains nothing and means a member was lost.
func TestExclusiveAndInclusiveGroups(t *testing.T) {
	mqtt, err := LoadMQTT()
	if err != nil {
		t.Fatalf("LoadMQTT: %v", err)
	}
	for _, tc := range []struct {
		platform, group string
		exclusive       bool
		keys            []string
	}{
		{"switch", "availability", true, []string{"availability", "availability_topic"}},
		{"image", "image_topic", true, []string{"image_topic", "url_topic"}},
		{"fan", "preset_modes", false, []string{"preset_mode_command_topic", "preset_modes"}},
		{"climate", "preset_modes", false, []string{"preset_mode_command_topic", "preset_modes"}},
		{"humidifier", "available_modes", false, []string{"mode_command_topic", "modes"}},
	} {
		for _, key := range tc.keys {
			entry := mqtt.Platforms[tc.platform].Keys[key]
			got := entry.Inclusive
			if tc.exclusive {
				got = entry.Exclusive
			}
			if got != tc.group {
				t.Errorf("%s.%s: group = %q, want %q (exclusive %t)", tc.platform, key, got, tc.group, tc.exclusive)
			}
		}
	}

	check := func(where string, keys map[string]SchemaKey) {
		members := map[string]int{}
		for _, k := range keys {
			if k.Exclusive != "" {
				members["exclusive "+k.Exclusive]++
			}
			if k.Inclusive != "" {
				members["inclusive "+k.Inclusive]++
			}
		}
		for group, n := range members {
			if n < 2 {
				t.Errorf("%s: %s has %d member", where, group, n)
			}
		}
	}
	for name, p := range mqtt.Platforms {
		check(name, p.Keys)
		for vn, v := range p.Variants {
			check(name+"/"+vn, v.Keys)
		}
	}
	check("device_discovery_schema", mqtt.DeviceDiscoverySchema)
	check("entity_common_schema", mqtt.EntityCommonSchema)
}

// TestAbbreviationsAreInvertible guards the abbreviation tables: two short keys
// mapping to the same long key would make a round-trip ambiguous, and a
// consumer expanding a payload would silently drop one of them.
func TestAbbreviationsAreInvertible(t *testing.T) {
	mqtt, err := LoadMQTT()
	if err != nil {
		t.Fatalf("LoadMQTT: %v", err)
	}
	for label, table := range map[string]map[string]string{
		"abbreviations":        mqtt.Abbreviations,
		"device_abbreviations": mqtt.DeviceAbbreviations,
		"origin_abbreviations": mqtt.OriginAbbreviations,
	} {
		if len(table) == 0 {
			t.Errorf("%s is empty", label)
			continue
		}
		seen := make(map[string]string, len(table))
		for short, long := range table {
			if prev, dup := seen[long]; dup {
				t.Errorf("%s: %q and %q both expand to %q", label, prev, short, long)
			}
			seen[long] = short
		}
	}
}

// TestEnergyAdmitsTotalStateClasses pins the relation that decides the long-term
// statistics of an energy sensor: Home Assistant records a sum for the two total
// classes and a mean, minimum and maximum for `measurement`
// (2026.12.3:components/sensor/recorder.py:66-75).
func TestEnergyAdmitsTotalStateClasses(t *testing.T) {
	rel, err := LoadRelations()
	if err != nil {
		t.Fatalf("LoadRelations: %v", err)
	}
	got, ok := rel.SensorDeviceClassStateClasses[string(SensorDeviceClassEnergy)]
	if !ok {
		t.Fatal("no state classes for device class energy")
	}
	for _, want := range []StateClass{StateClassTotal, StateClassTotalIncreasing} {
		if !slices.Contains(got, string(want)) {
			t.Errorf("energy does not admit %s (got %v)", want, got)
		}
	}
	if slices.Contains(got, string(StateClassMeasurement)) {
		t.Errorf("energy unexpectedly admits measurement (got %v)", got)
	}
}

// TestAmbiguousUnitsCarryTheMicroSign pins the rewrite consumers must mirror:
// Home Assistant's MQTT sensor rewrites the legacy micro sign U+00B5 to U+03BC
// before validating the unit (2026.10.4:components/mqtt/sensor.py:141-143), so
// a payload with the legacy sign is accepted but stored under another spelling
// than the one sent.
func TestAmbiguousUnitsCarryTheMicroSign(t *testing.T) {
	rel, err := LoadRelations()
	if err != nil {
		t.Fatalf("LoadRelations: %v", err)
	}
	if len(rel.AmbiguousUnits) == 0 {
		t.Fatal("AmbiguousUnits is empty")
	}
	var found bool
	for from, to := range rel.AmbiguousUnits {
		for _, r := range from {
			if r == 'µ' {
				found = true
				if !containsRune(to, 'μ') {
					t.Errorf("%q maps to %q, which is not the canonical micro sign", from, to)
				}
			}
		}
	}
	if !found {
		t.Error("no U+00B5 spelling in AmbiguousUnits — has HA stopped normalising it?")
	}
}

func containsRune(s string, want rune) bool {
	for _, r := range s {
		if r == want {
			return true
		}
	}
	return false
}

// TestGeneratedPlatformsMatchTheTable guards the codegen against the data: a
// stale gen_vocab.go would hand consumers compile-time constants that the
// embedded schemas no longer know.
func TestGeneratedPlatformsMatchTheTable(t *testing.T) {
	mqtt, err := LoadMQTT()
	if err != nil {
		t.Fatalf("LoadMQTT: %v", err)
	}
	if len(Platforms()) != len(mqtt.SupportedComponents) {
		t.Fatalf("generated Platforms has %d entries, table has %d — run `make generate`",
			len(Platforms()), len(mqtt.SupportedComponents))
	}
	for _, p := range Platforms() {
		if !p.Valid() {
			t.Errorf("generated Platform %q fails its own Valid()", p)
		}
		if _, ok := mqtt.Platforms[string(p)]; !ok {
			t.Errorf("generated Platform %q has no schema — gen_vocab.go is stale", p)
		}
	}
}

// TestGeneratedVocabulariesMatchEnums checks the same staleness for the value
// vocabularies, using two that consumers touch most.
func TestGeneratedVocabulariesMatchEnums(t *testing.T) {
	enums, err := LoadEnums()
	if err != nil {
		t.Fatalf("LoadEnums: %v", err)
	}
	for _, tc := range []struct {
		key   string
		valid func(string) bool
	}{
		{"sensor_device_class", func(v string) bool { return SensorDeviceClass(v).Valid() }},
		{"sensor_state_class", func(v string) bool { return StateClass(v).Valid() }},
		{"entity_category", func(v string) bool { return EntityCategory(v).Valid() }},
		{"hvac_mode", func(v string) bool { return HVACMode(v).Valid() }},
	} {
		values, ok := enums[tc.key]
		if !ok {
			t.Errorf("enums.json has no %q", tc.key)
			continue
		}
		for _, v := range values {
			if !tc.valid(v) {
				t.Errorf("%s: %q is in the table but not generated — run `make generate`", tc.key, v)
			}
		}
	}
}

// TestSnapshotConstantsMatchTheData guards the sed-stamping in script/stamp.sh.
// The constants and data/snapshot.json are written by two different steps, and
// nothing but this test notices when one of them is skipped.
func TestSnapshotConstantsMatchTheData(t *testing.T) {
	if SnapshotVersion == "" {
		t.Fatal("SnapshotVersion is empty")
	}
	if SnapshotRef == "" {
		t.Fatal("SnapshotRef is empty")
	}
	raw, err := ReadFile("snapshot.json")
	if err != nil {
		t.Fatalf("ReadFile(snapshot.json): %v", err)
	}
	var snap struct {
		Version string `json:"version"`
		Ref     string `json:"ref"`
	}
	if err := json.Unmarshal(raw, &snap); err != nil {
		t.Fatalf("decode snapshot.json: %v", err)
	}
	if snap.Version != SnapshotVersion {
		t.Errorf("SnapshotVersion = %q, snapshot.json says %q — stamping was skipped",
			SnapshotVersion, snap.Version)
	}
	if snap.Ref != SnapshotRef {
		t.Errorf("SnapshotRef = %q, snapshot.json says %q — stamping was skipped",
			SnapshotRef, snap.Ref)
	}
}

// TestSnapshotStampsAreWellFormed pins the shape of the two stamped constants:
// Home Assistant's CalVer and a `git describe --tags` of it. The patterns are
// script/gen's (snapshot.check), which refuses any other stamp.
func TestSnapshotStampsAreWellFormed(t *testing.T) {
	version := regexp.MustCompile(`^\d{4}\.\d{1,2}\.\d+$`)
	ref := regexp.MustCompile(`^[0-9A-Za-z][0-9A-Za-z._-]{0,63}$`)
	if !version.MatchString(SnapshotVersion) {
		t.Errorf("SnapshotVersion = %q, not a Home Assistant CalVer", SnapshotVersion)
	}
	if !ref.MatchString(SnapshotRef) {
		t.Errorf("SnapshotRef = %q, not a git describe of a release", SnapshotRef)
	}
}

// TestIconsCoverTheCommonDomains keeps the Stage 0 icon harvest honest: an
// empty map would mean the glob stopped matching after an HA layout change.
func TestIconsCoverTheCommonDomains(t *testing.T) {
	icons, err := LoadIcons()
	if err != nil {
		t.Fatalf("LoadIcons: %v", err)
	}
	for _, domain := range []string{"sensor", "binary_sensor", "switch"} {
		entries, ok := icons[domain]
		if !ok || len(entries) == 0 {
			t.Errorf("no icons for domain %q", domain)
		}
	}
}

// TestSchemaKeyTypesAreUsable pins the field a consumer generates typed structs
// from. Two properties matter more than breadth: the type must be one of the
// five names a generator can switch on, and it must be per-platform — `max` is
// a float on `number` and an integer on `text`, and a table that flattened
// them would hand every consumer the wrong type on one of the two.
func TestSchemaKeyTypesAreUsable(t *testing.T) {
	mqtt, err := LoadMQTT()
	if err != nil {
		t.Fatalf("LoadMQTT: %v", err)
	}
	known := map[string]bool{"bool": true, "int": true, "float": true, "list": true, "str": true}

	typed := 0
	for platform, schema := range mqtt.Platforms {
		all := make([]map[string]SchemaKey, 0, 1+len(schema.Variants))
		all = append(all, schema.Keys)
		for _, v := range schema.Variants {
			all = append(all, v.Keys)
		}
		for _, keys := range all {
			for name, entry := range keys {
				if entry.Type == "" {
					continue
				}
				typed++
				if !known[entry.Type] {
					t.Errorf("%s.%s: type %q is not one a generator can switch on",
						platform, name, entry.Type)
				}
			}
		}
	}
	if typed < 300 {
		t.Errorf("only %d keys carry a type — the extraction lost the validators", typed)
	}

	for _, tc := range []struct{ platform, key, want string }{
		{"number", "max", "float"},
		{"cover", "position_open", "int"},
		{"switch", "qos", "int"},
		{"switch", "retain", "bool"},
		{"switch", "group", "list"},
		{"sensor", "options", "list"},
		{"climate", "temp_step", "float"},
		{"binary_sensor", "off_delay", "int"},
	} {
		got := mqtt.Platforms[tc.platform].Keys[tc.key].Type
		if got != tc.want {
			t.Errorf("%s.%s: type = %q, want %q", tc.platform, tc.key, got, tc.want)
		}
	}
}

// TestUnitEnumsAreUnitOfClasses pins which names of homeassistant/const.py are
// units: the extractor keeps only module globals named UnitOf*, which is what
// keeps the _DEPRECATED_* placeholder constants out of the catalog. Any other
// name in units.enums means that filter stopped holding.
func TestUnitEnumsAreUnitOfClasses(t *testing.T) {
	units, err := LoadUnits()
	if err != nil {
		t.Fatalf("LoadUnits: %v", err)
	}
	if len(units.Enums) < 20 {
		t.Errorf("only %d unit enums — the UnitOf* walk lost its classes", len(units.Enums))
	}
	for name := range units.Enums {
		if !strings.HasPrefix(name, "UnitOf") {
			t.Errorf("units.enums has %q, not a UnitOf* class", name)
		}
	}
}

// TestNoUnitIsAUnit pins that Home Assistant's "no unit" (None)
// survives the extraction as "" — number aqi and ph admit only it, power_factor
// it and % (2026.10.4:components/number/const.py:539, :594, :599), and the
// unitless converter lists it (util/unit_conversion.py:951-956).
func TestNoUnitIsAUnit(t *testing.T) {
	rel, err := LoadRelations()
	if err != nil {
		t.Fatalf("LoadRelations: %v", err)
	}
	for dc, want := range map[string][]string{"aqi": {""}, "ph": {""}} {
		if got := rel.NumberDeviceClassUnits[dc]; !slices.Equal(got, want) {
			t.Errorf("number %s units = %q, want %q", dc, got, want)
		}
	}
	if got := rel.NumberDeviceClassUnits["power_factor"]; !slices.Contains(got, "") || !slices.Contains(got, "%") {
		t.Errorf("number power_factor units = %q, want both \"\" and %%", got)
	}
	units, err := LoadUnits()
	if err != nil {
		t.Fatalf("LoadUnits: %v", err)
	}
	if got := units.Converters["unitless"]; !slices.Contains(got, "") {
		t.Errorf("unitless converter = %q, want it to list \"\" (no unit)", got)
	}
}

// TestListWhitelistsAreExtracted pins that a list whose members an In validates
// yields its whitelist, at 2026.10.4 light's json supported_color_modes
// (components/mqtt/light/schema_json.py:121-125) and the supported_features of
// vacuum (vacuum.py:185) and alarm_control_panel (alarm_control_panel.py:75).
func TestListWhitelistsAreExtracted(t *testing.T) {
	mqtt, err := LoadMQTT()
	if err != nil {
		t.Fatalf("LoadMQTT: %v", err)
	}
	cases := map[string]SchemaKey{
		"light json supported_color_modes":       mqtt.Platforms["light"].Variants["json"].Keys["supported_color_modes"],
		"vacuum supported_features":              mqtt.Platforms["vacuum"].Keys["supported_features"],
		"alarm_control_panel supported_features": mqtt.Platforms["alarm_control_panel"].Keys["supported_features"],
	}
	for name, key := range cases {
		if len(key.Allowed) == 0 {
			t.Errorf("%s: no Allowed whitelist", name)
		}
	}
}
