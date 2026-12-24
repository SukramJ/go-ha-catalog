// SPDX-License-Identifier: MIT
// Copyright (C) 2026 The go-ha-catalog Authors.

// Package hacatalog embeds the Home Assistant MQTT-discovery vocabulary,
// extracted from a home-assistant/core checkout.
//
// It is a data artifact, not a lookup framework. The package hands out the
// tables as decoded Go values and the vocabularies as typed constants; it does
// not decide which device class suits a parameter, does not validate a payload
// and does not build a topic. That semantics belongs in the consumer — see
// go-hamqtt. Resolution logic has no place here: each consumer puts its own
// policy on top of the same facts.
//
// The catalog tracks Home Assistant's monthly CalVer through [SnapshotVersion],
// while the module itself is tagged SemVer. The two are deliberately decoupled:
// an upstream CalVer can never be a Go major version.
//
// Every accessor decodes lazily and caches, so the init cost of an unused table
// is never paid, and hands out a deep copy of the cached table: the caller owns
// the result and may modify it without reaching another caller in the process.
// A caller on a hot path keeps its own result rather than loading per lookup.
package hacatalog

import (
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"maps"
	"slices"
	"sync"
)

// SnapshotVersion is the Home Assistant release this catalog was generated
// from, in Home Assistant's own CalVer.
const SnapshotVersion = "2026.12.3"

// SnapshotRef is the exact core checkout the generator ran against, as
// `git describe --tags` reported it. It exists to diagnose drift: two catalogs
// can share a SnapshotVersion and still differ if one was cut from a commit
// past the release tag ("2026.10.4-3-gabc1234").
const SnapshotRef = "2026.12.3"

// The `all:` prefix is required. Without it `go:embed` silently skips files
// whose names begin with `_` or `.`, and the omission only surfaces at runtime
// as a missing table.
//
//go:embed all:data
var data embed.FS

// ReadFile returns the raw bytes of one catalog file, e.g. "mqtt.json".
// Callers that want a decoded table should use the typed accessors instead.
func ReadFile(name string) ([]byte, error) {
	return data.ReadFile("data/" + name)
}

// ReadDir lists the catalog files.
func ReadDir() ([]fs.DirEntry, error) {
	return data.ReadDir("data")
}

// FS exposes the embedded tree for callers that want to walk it themselves.
func FS() fs.FS { return data }

// ---------------------------------------------------------------------------
// table types
// ---------------------------------------------------------------------------

// SchemaKey describes one JSON key that Home Assistant's MQTT discovery accepts
// on a platform, as declared by that platform's DISCOVERY_SCHEMA.
type SchemaKey struct {
	// Required reports whether the key is vol.Required rather than vol.Optional.
	Required bool `json:"required"`
	// Default is the schema's default, or nil when the marker declares none.
	Default any `json:"default,omitempty"`
	// Allowed is the value whitelist when the validator is a vol.In(...);
	// nil means the schema does not constrain the value: most lists of modes
	// (climate's modes and fan_modes) have none.
	//
	// The values are in string form whatever Type says, sorted as strings:
	// `qos` carries ["0","1","2"] (Type "int"), climate's `precision`
	// ["0.1","0.5","1"] (Type "float"). Compare a payload value after
	// formatting it per Type. A whitelist hidden inside a function validator
	// is not seen: `qos` carries Allowed only on light's json schema, because
	// everywhere else core validates it through valid_qos_schema, a function
	// around the In (2026.10.4:components/mqtt/util.py:46, :329-332).
	Allowed []string `json:"allowed,omitempty"`
	// Type names the JSON type the key's validator accepts: "bool", "int",
	// "float", "list" or "str". Empty when the validator says nothing useful.
	//
	// It exists because JSON cannot tell 1 from 1.0, and a consumer generating
	// typed structs from this catalog would otherwise have to guess whether
	// min_temp is an integer or a float.
	Type string `json:"type,omitempty"`
	// Exclusive names the key's vol.Exclusive group: a payload may carry at
	// most one key of the group (availability_topic or availability). Empty
	// when the key belongs to none.
	Exclusive string `json:"exclusive,omitempty"`
	// Inclusive names the key's vol.Inclusive group: a payload carries all
	// keys of the group or none (fan's preset_mode_command_topic and
	// preset_modes). Empty when the key belongs to none.
	Inclusive string `json:"inclusive,omitempty"`
}

// PlatformSchema is the set of discovery keys one MQTT platform accepts.
// Exactly one of Keys or Variants is populated: `light` and `infrared` dispatch
// to sub-schemas instead of validating directly, and for those Discriminator
// names the payload key that selects the variant.
//
// The platform's *name* is the generated [Platform] type; this is its schema.
type PlatformSchema struct {
	Keys          map[string]SchemaKey `json:"keys,omitempty"`
	Discriminator string               `json:"discriminator,omitempty"`
	Variants      map[string]Variant   `json:"variants,omitempty"`
}

// Variant is one sub-schema of a dispatching platform.
type Variant struct {
	Keys map[string]SchemaKey `json:"keys"`
}

// MQTT is the extract of Home Assistant's MQTT integration: the discovery
// schemas, the abbreviation tables, and the device-bundle schema.
type MQTT struct {
	// Abbreviations maps the short discovery key to its long form
	// ("dev_cla" -> "device_class"). Home Assistant accepts either.
	Abbreviations map[string]string `json:"abbreviations"`
	// DeviceAbbreviations applies inside the `device` block only.
	DeviceAbbreviations map[string]string `json:"device_abbreviations"`
	// OriginAbbreviations applies inside the `origin` block only.
	OriginAbbreviations map[string]string `json:"origin_abbreviations"`

	// SupportedComponents is the whitelist for a device bundle's
	// components[*].platform. A child device's components are narrower: their
	// platform must be one of EntityPlatforms.
	SupportedComponents []string `json:"supported_components"`
	// EntityPlatforms is core's ENTITY_PLATFORMS, in core's order: the
	// supported components that are entity platforms (all but
	// device_automation and tag at 2026.10.4). From 2026.11 it is the
	// whitelist for a child device's components[*].platform
	// (2026.11.3:components/mqtt/schemas.py:282-287).
	EntityPlatforms []string `json:"entity_platforms"`

	Platforms map[string]PlatformSchema `json:"platforms"`

	// DeviceDiscoverySchema is the device-based bundle published at
	// <prefix>/device/[<node_id>/]<object_id>/config
	// (2026.12.3:components/mqtt/discovery.py:75-78).
	DeviceDiscoverySchema map[string]SchemaKey `json:"device_discovery_schema"`
	// DeviceDiscoveryRequiredOneOf lists groups of DeviceDiscoverySchema keys:
	// of each inner list Home Assistant requires at least one key in a
	// bundle, though no member is Required on its own (from 2026.11:
	// components or child_devices). Empty when no such rule exists.
	DeviceDiscoveryRequiredOneOf [][]string `json:"device_discovery_required_one_of"`
	// ChildDeviceDiscoverySchema is the schema of one element of a bundle's
	// child_devices list; empty before Home Assistant 2026.11.
	ChildDeviceDiscoverySchema map[string]SchemaKey `json:"child_device_discovery_schema"`
	// EntityCommonSchema holds the keys every entity accepts.
	EntityCommonSchema map[string]SchemaKey `json:"entity_common_schema"`
	// DeviceInfoSchema is the `device` block of a per-entity discovery
	// payload; OriginInfoSchema is the `origin` block.
	DeviceInfoSchema map[string]SchemaKey `json:"device_info_schema"`
	OriginInfoSchema map[string]SchemaKey `json:"origin_info_schema"`
	// BundleDeviceInfoSchema is the `device` block of a device bundle. From
	// 2026.11 it is stricter than DeviceInfoSchema: the per-entity block
	// gains child_device, the bundle's does not
	// (2026.11.3:components/mqtt/schemas.py:193-201, :205-211).
	BundleDeviceInfoSchema map[string]SchemaKey `json:"bundle_device_info_schema"`
	// DeviceInfoRequiredOneOf lists groups of device-block keys: of each
	// inner list Home Assistant requires at least one (identifiers or
	// connections), though no member is Required on its own.
	DeviceInfoRequiredOneOf [][]string `json:"device_info_required_one_of"`

	// FeatureStrings covers the two platforms that carry feature names as
	// strings in the payload rather than inferring them from topic presence:
	// "alarm_control_panel" and "vacuum" list the names a payload may carry,
	// and "vacuum_default" (not a platform) lists vacuum's default set.
	FeatureStrings map[string][]string `json:"feature_strings"`
}

// Relations holds the cross-field tables: which state classes a device class
// admits, the default display precision per device class, and the unit
// spellings Home Assistant rewrites.
type Relations struct {
	// SensorDeviceClassStateClasses maps a sensor device class to the state
	// classes it admits. An empty slice means the device class admits none.
	SensorDeviceClassStateClasses map[string][]string `json:"sensor_device_class_state_classes"`
	// SensorUnitsPrecision is, per device class, one unit and the default
	// display precision in it.
	SensorUnitsPrecision map[string]UnitPrecision `json:"sensor_units_precision"`
	// SensorDefaultPrecisionLimit is how many decimals a sensor in another
	// unit may show beyond its device class's SensorUnitsPrecision
	// (2026.12.3:components/sensor/entity.py:790-811).
	SensorDefaultPrecisionLimit *int `json:"sensor_default_precision_limit"`
	// AmbiguousUnits maps a unit spelling Home Assistant rewrites to the
	// canonical form it rewrites it to: the legacy micro sign U+00B5 to
	// U+03BC, and "VAr" in a unit ("kVAr", "VArh") to "var".
	//
	// Emit the canonical form: it is what Home Assistant stores, so the two
	// planes agree without a translation step. MQTT rewrites a payload's unit
	// before it validates it (2026.10.4:components/mqtt/sensor.py:141-143), so
	// the other spelling is accepted: a mismatch is an advisory, never a
	// reason to withhold the entity.
	AmbiguousUnits map[string]string `json:"ambiguous_units"`
	// NumberDeviceClassUnits is the number platform's device class to unit map.
	// A unit "" means "no unit" (Home Assistant's None): aqi admits only that,
	// power_factor "%" or none. A device class absent from the map is not
	// constrained by it.
	NumberDeviceClassUnits map[string][]string `json:"number_device_class_units"`
}

// UnitPrecision is one unit of a device class and the default display precision
// in that unit.
type UnitPrecision struct {
	Unit      string `json:"unit"`
	Precision int    `json:"precision"`
}

// Units holds the UnitOf* vocabularies and the converter unit sets.
type Units struct {
	// Enums maps the Python enum name ("UnitOfPower") to its member values.
	Enums map[string][]string `json:"enums"`
	// Converters maps a unit class ("power") to every unit convertible within it.
	// A unit "" means "no unit" (Home Assistant's None), as in "unitless".
	Converters map[string][]string `json:"converters"`
}

// Sensor is Home Assistant's own generated sensor table.
type Sensor struct {
	// DeviceClassUnits maps a sensor device class to its admitted units. A
	// unit "" means "no unit" (Home Assistant's None); a device class absent
	// from the map is not constrained by it.
	DeviceClassUnits     map[string][]string `json:"device_class_units"`
	NumericDeviceClasses []string            `json:"numeric_device_classes"`
	StateClasses         []string            `json:"state_classes"`
	StateClassUnits      map[string][]string `json:"state_class_units"`
	ConvertibleUnits     map[string][]string `json:"convertible_units"`
}

// Icon is Home Assistant's icon declaration for one device class: a default
// MDI name, plus optional per-state and per-range overrides.
type Icon struct {
	Default string            `json:"default"`
	State   map[string]string `json:"state,omitempty"`
	Range   map[string]string `json:"range,omitempty"`
	// StateAttributes holds the icons of one state attribute's values, keyed
	// by the attribute (climate's "fan_mode", "hvac_action"), each again a
	// default with per-value overrides. At this snapshot only a domain's "_"
	// entry carries it.
	StateAttributes map[string]Icon `json:"state_attributes,omitempty"`
}

// ---------------------------------------------------------------------------
// accessors
// ---------------------------------------------------------------------------

type table[T any] struct {
	once  sync.Once
	value T
	err   error
}

// get decodes the table once and returns clone of the cached value, so no
// caller ever holds a map or slice of the cache (or of another caller).
func (t *table[T]) get(name string, clone func(T) T) (T, error) {
	t.once.Do(func() {
		raw, err := ReadFile(name)
		if err != nil {
			t.err = fmt.Errorf("hacatalog: read %s: %w", name, err)
			return
		}
		if err := json.Unmarshal(raw, &t.value); err != nil {
			t.err = fmt.Errorf("hacatalog: decode %s: %w", name, err)
		}
	})
	if t.err != nil {
		var zero T
		return zero, t.err
	}
	return clone(t.value), nil
}

var (
	mqttTable      table[MQTT]
	relationsTable table[Relations]
	unitsTable     table[Units]
	sensorTable    table[Sensor]
	// deviceClasses is HA's generated per-domain device-class list.
	deviceClassTable table[map[string][]string]
	// icons is keyed domain -> device_class (or "_" for the domain default).
	iconTable table[map[string]map[string]Icon]
	// features is keyed platform -> feature name -> bit value.
	featureTable table[map[string]map[string]int]
	// enums is keyed vocabulary name -> member values.
	enumTable table[map[string][]string]
)

// LoadMQTT returns the MQTT discovery extract.
func LoadMQTT() (MQTT, error) { return mqttTable.get("mqtt.json", cloneMQTT) }

// LoadRelations returns the cross-field tables.
func LoadRelations() (Relations, error) {
	return relationsTable.get("relations.json", cloneRelations)
}

// LoadUnits returns the unit vocabularies and converter sets.
func LoadUnits() (Units, error) { return unitsTable.get("units.json", cloneUnits) }

// LoadSensor returns Home Assistant's own generated sensor table.
func LoadSensor() (Sensor, error) { return sensorTable.get("sensor.json", cloneSensor) }

// LoadDeviceClasses returns the per-domain device-class lists, straight from
// Home Assistant's generated/device_classes.json — the table hassfest keeps
// current in HA's own CI.
func LoadDeviceClasses() (map[string][]string, error) {
	return deviceClassTable.get("device_classes.json", cloneLists)
}

// LoadIcons returns the icon declarations, keyed domain then device class.
// The key "_" is the domain's default icon.
func LoadIcons() (map[string]map[string]Icon, error) {
	return iconTable.get("icons.json", func(m map[string]map[string]Icon) map[string]map[string]Icon {
		return cloneMap(m, func(icons map[string]Icon) map[string]Icon { return cloneMap(icons, cloneIcon) })
	})
}

// LoadFeatures returns the entity feature bitmasks, keyed platform then feature
// name. A discovery payload does not carry these: Home Assistant infers the
// features from topic presence, or from names (MQTT.FeatureStrings). A consumer
// projecting a device model onto MQTT still needs to know which exist.
func LoadFeatures() (map[string]map[string]int, error) {
	return featureTable.get("features.json", func(m map[string]map[string]int) map[string]map[string]int {
		return cloneMap(m, maps.Clone)
	})
}

// LoadEnums returns the raw vocabulary lists. Prefer the generated typed
// constants; this is the escape hatch for iterating a vocabulary at runtime.
func LoadEnums() (map[string][]string, error) { return enumTable.get("enums.json", cloneLists) }

// ---------------------------------------------------------------------------
// deep copies
// ---------------------------------------------------------------------------
//
// Each table type has one clone; TestLoadResultsShareNothing walks the results
// by reflection, so a field added without a line here fails it. nil stays nil
// and an empty slice stays empty, not nil: "admits none" and "absent" differ.

// cloneMap copies m, applying clone to every value.
func cloneMap[K comparable, V any](m map[K]V, clone func(V) V) map[K]V {
	if m == nil {
		return nil
	}
	out := make(map[K]V, len(m))
	for k, v := range m {
		out[k] = clone(v)
	}
	return out
}

func cloneLists(m map[string][]string) map[string][]string {
	return cloneMap(m, slices.Clone[[]string])
}

func cloneKeys(m map[string]SchemaKey) map[string]SchemaKey {
	return cloneMap(m, func(k SchemaKey) SchemaKey {
		k.Default = cloneJSON(k.Default)
		k.Allowed = slices.Clone(k.Allowed)
		return k
	})
}

// cloneGroups copies a list of key groups, each inner list too.
func cloneGroups(g [][]string) [][]string {
	if g == nil {
		return nil
	}
	out := make([][]string, len(g))
	for i, group := range g {
		out[i] = slices.Clone(group)
	}
	return out
}

// cloneJSON copies a value encoding/json decoded into an any.
func cloneJSON(v any) any {
	switch v := v.(type) {
	case map[string]any:
		return cloneMap(v, cloneJSON)
	case []any:
		if v == nil {
			return []any(nil) // a decoded null slice stays a typed nil
		}
		out := make([]any, len(v))
		for i, e := range v {
			out[i] = cloneJSON(e)
		}
		return out
	default:
		return v
	}
}

func cloneMQTT(m MQTT) MQTT {
	m.Abbreviations = maps.Clone(m.Abbreviations)
	m.DeviceAbbreviations = maps.Clone(m.DeviceAbbreviations)
	m.OriginAbbreviations = maps.Clone(m.OriginAbbreviations)
	m.SupportedComponents = slices.Clone(m.SupportedComponents)
	m.EntityPlatforms = slices.Clone(m.EntityPlatforms)
	m.Platforms = cloneMap(m.Platforms, func(p PlatformSchema) PlatformSchema {
		p.Keys = cloneKeys(p.Keys)
		p.Variants = cloneMap(p.Variants, func(v Variant) Variant {
			v.Keys = cloneKeys(v.Keys)
			return v
		})
		return p
	})
	m.DeviceDiscoverySchema = cloneKeys(m.DeviceDiscoverySchema)
	m.DeviceDiscoveryRequiredOneOf = cloneGroups(m.DeviceDiscoveryRequiredOneOf)
	m.ChildDeviceDiscoverySchema = cloneKeys(m.ChildDeviceDiscoverySchema)
	m.BundleDeviceInfoSchema = cloneKeys(m.BundleDeviceInfoSchema)
	m.DeviceInfoRequiredOneOf = cloneGroups(m.DeviceInfoRequiredOneOf)
	m.EntityCommonSchema = cloneKeys(m.EntityCommonSchema)
	m.DeviceInfoSchema = cloneKeys(m.DeviceInfoSchema)
	m.OriginInfoSchema = cloneKeys(m.OriginInfoSchema)
	m.FeatureStrings = cloneLists(m.FeatureStrings)
	return m
}

func cloneRelations(r Relations) Relations {
	r.SensorDeviceClassStateClasses = cloneLists(r.SensorDeviceClassStateClasses)
	r.SensorUnitsPrecision = maps.Clone(r.SensorUnitsPrecision)
	if r.SensorDefaultPrecisionLimit != nil {
		limit := *r.SensorDefaultPrecisionLimit
		r.SensorDefaultPrecisionLimit = &limit
	}
	r.AmbiguousUnits = maps.Clone(r.AmbiguousUnits)
	r.NumberDeviceClassUnits = cloneLists(r.NumberDeviceClassUnits)
	return r
}

func cloneUnits(u Units) Units {
	u.Enums = cloneLists(u.Enums)
	u.Converters = cloneLists(u.Converters)
	return u
}

func cloneSensor(s Sensor) Sensor {
	s.DeviceClassUnits = cloneLists(s.DeviceClassUnits)
	s.NumericDeviceClasses = slices.Clone(s.NumericDeviceClasses)
	s.StateClasses = slices.Clone(s.StateClasses)
	s.StateClassUnits = cloneLists(s.StateClassUnits)
	s.ConvertibleUnits = cloneLists(s.ConvertibleUnits)
	return s
}

func cloneIcon(i Icon) Icon {
	i.State = maps.Clone(i.State)
	i.Range = maps.Clone(i.Range)
	i.StateAttributes = cloneMap(i.StateAttributes, cloneIcon)
	return i
}
