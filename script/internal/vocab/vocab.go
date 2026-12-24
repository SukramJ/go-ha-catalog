// SPDX-License-Identifier: MIT
// Copyright (C) 2026 The go-ha-catalog Authors.

// Package vocab is the one definition of which catalog values become Go
// constants and what those constants are called. script/gen writes them and
// script/hadiff diffs them; sharing the rule is what keeps hadiff's verdict
// honest about what a regeneration does to the generated API.
package vocab

import (
	"fmt"
	"slices"
	"strings"
	"unicode"
)

// Vocab describes one generated Go type: the JSON key it reads in enums.json,
// the Go type name, and the doc comment that type carries.
type Vocab struct {
	Key  string // key in enums.json
	Name string // Go type name
	Doc  string
}

// PlatformType is the Go type generated from mqtt.json's
// supported_components; it is not in [List] because its values come from
// another file.
const PlatformType = "Platform"

// PlatformDoc is the doc comment of [PlatformType].
const PlatformDoc = "Platform is an MQTT-capable Home Assistant platform. It is the value of a\ndevice bundle's components[*].platform, and the whitelist Home Assistant\nvalidates that key against."

// List holds the vocabularies of enums.json that become Go types, in the
// order script/gen writes them.
var List = []Vocab{
	{"entity_category", "EntityCategory", "EntityCategory is Home Assistant's entity category: a hint that an entity is\nconfiguration or diagnostics rather than primary state."},
	{"sensor_state_class", "StateClass", "StateClass tells Home Assistant how to aggregate a sensor over time. Getting\nit wrong corrupts long-term statistics irreversibly, so check it against\n[Relations.SensorDeviceClassStateClasses] rather than guessing."},
	{"sensor_device_class", "SensorDeviceClass", "SensorDeviceClass is the device class vocabulary of the sensor platform."},
	{"binary_sensor_device_class", "BinarySensorDeviceClass", "BinarySensorDeviceClass is the device class vocabulary of the binary_sensor platform."},
	{"number_device_class", "NumberDeviceClass", "NumberDeviceClass is the device class vocabulary of the number platform."},
	{"cover_device_class", "CoverDeviceClass", "CoverDeviceClass is the device class vocabulary of the cover platform."},
	{"switch_device_class", "SwitchDeviceClass", "SwitchDeviceClass is the device class vocabulary of the switch platform."},
	{"button_device_class", "ButtonDeviceClass", "ButtonDeviceClass is the device class vocabulary of the button platform."},
	{"event_device_class", "EventDeviceClass", "EventDeviceClass is the device class vocabulary of the event platform."},
	{"update_device_class", "UpdateDeviceClass", "UpdateDeviceClass is the device class vocabulary of the update platform."},
	{"humidifier_device_class", "HumidifierDeviceClass", "HumidifierDeviceClass is the device class vocabulary of the humidifier platform."},
	{"valve_device_class", "ValveDeviceClass", "ValveDeviceClass is the device class vocabulary of the valve platform."},
	{"media_player_device_class", "MediaPlayerDeviceClass", "MediaPlayerDeviceClass is the device class vocabulary of the media_player platform."},
	{"number_mode", "NumberMode", "NumberMode selects how Home Assistant renders a number entity."},
	{"text_mode", "TextMode", "TextMode selects how Home Assistant renders a text entity."},
	{"device_tracker_source_type", "SourceType", "SourceType is a device_tracker's positioning source. \"router\" is what makes a\ntracker usable for presence without any coordinates."},
	{"hvac_mode", "HVACMode", "HVACMode is a climate entity's operating mode."},
	{"hvac_action", "HVACAction", "HVACAction is what a climate entity is currently doing, as opposed to what it\nis set to."},
	{"color_mode", "ColorMode", "ColorMode is a light's color capability. Valid covers Home Assistant's whole\nColorMode enum, \"unknown\" included; the narrower MQTT whitelist for the json\nschema's supported_color_modes is LoadMQTT's\nPlatforms[\"light\"].Variants[\"json\"].Keys[\"supported_color_modes\"].Allowed."},
	{"cover_state", "CoverState", "CoverState is a cover's reported state."},
	{"valve_state", "ValveState", "ValveState is a valve's reported state."},
	{"lock_state", "LockState", "LockState is a lock's reported state."},
	{"alarm_state", "AlarmState", "AlarmState is an alarm control panel's reported state."},
	{"vacuum_activity", "VacuumActivity", "VacuumActivity is a vacuum's reported activity."},
	{"lawn_mower_activity", "LawnMowerActivity", "LawnMowerActivity is a lawn mower's reported activity."},
	{"humidifier_action", "HumidifierAction", "HumidifierAction is what a humidifier is currently doing."},
	{"media_player_state", "MediaPlayerState", "MediaPlayerState is a media player's reported state."},
}

// initialisms Go style wants fully upper-cased inside an identifier.
var initialisms = map[string]string{
	"aqi": "AQI", "co": "CO", "co2": "CO2", "cpu": "CPU", "gps": "GPS",
	"hvac": "HVAC", "id": "ID", "ip": "IP", "no": "NO", "no2": "NO2",
	"nox": "NOx", "o3": "O3", "ph": "PH", "pm1": "PM1", "pm10": "PM10", "pm4": "PM4",
	"pm25": "PM25", "ppm": "PPM", "so2": "SO2", "tv": "TV", "url": "URL",
	"uv": "UV", "vocs": "VOCs", "ac": "AC", "dc": "DC",
}

// Constant is one generated constant: its Go identifier and its wire value.
type Constant struct {
	Name  string
	Value string
}

// CollisionError reports two distinct values of one vocabulary that map to the
// same Go identifier. Keeping either would make the constant's value depend on
// which other values exist, so a later addition could silently re-point it.
type CollisionError struct {
	Type   string
	Name   string
	Values [2]string
}

func (e *CollisionError) Error() string {
	return fmt.Sprintf("%s: %q and %q both map to %s; add a naming rule to script/internal/vocab",
		e.Type, e.Values[0], e.Values[1], e.Name)
}

// Constants returns the constants script/gen declares for one vocabulary,
// sorted by value. A value listed twice yields one constant. Two distinct
// values that map to the same identifier are a *CollisionError: the generator
// refuses rather than pick one.
func Constants(typeName string, values []string) ([]Constant, error) {
	sorted := slices.Clone(values)
	slices.Sort(sorted)
	sorted = slices.Compact(sorted)

	seen := make(map[string]string, len(sorted))
	out := make([]Constant, 0, len(sorted))
	for _, v := range sorted {
		name := ConstName(typeName, v)
		if prev, dup := seen[name]; dup {
			return nil, &CollisionError{Type: typeName, Name: name, Values: [2]string{prev, v}}
		}
		seen[name] = v
		out = append(out, Constant{Name: name, Value: v})
	}
	return out, nil
}

// ConstName is the identifier of value's constant in the type typeName. The
// type name comes first, so the result starts with an upper-case letter even
// when the value starts with a digit.
func ConstName(typeName, value string) string {
	return typeName + Ident(value)
}

// Ident turns a wire value into the CamelCase suffix of its constant: the
// value is split at every rune that is neither a letter nor a digit, each part
// is title-cased (or upper-cased when it is a known initialism), and the parts
// are joined. A value without letters or digits yields "Unknown". The result
// is only ever used behind a type name ([ConstName]), which is why a leading
// digit needs no guard.
func Ident(value string) string {
	fields := strings.FieldsFunc(value, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
	var b strings.Builder
	for _, f := range fields {
		lower := strings.ToLower(f)
		if up, ok := initialisms[lower]; ok {
			b.WriteString(up)
			continue
		}
		r := []rune(lower)
		r[0] = unicode.ToUpper(r[0])
		b.WriteString(string(r))
	}
	if b.Len() == 0 {
		return "Unknown"
	}
	return b.String()
}
