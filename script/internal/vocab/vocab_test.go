// SPDX-License-Identifier: MIT
// Copyright (C) 2026 The go-ha-catalog Authors. Portions derived from Home Assistant Core, Copyright The Home Assistant Authors, Apache-2.0.

package vocab

import (
	"encoding/json"
	"errors"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// TestCollisionIsAnError pins the generator's refusal: "heat-cool" beside
// "heat_cool" would leave one constant whose value depends on sort order, so
// an added value could silently re-point HVACModeHeatCool.
func TestCollisionIsAnError(t *testing.T) {
	_, err := Constants("HVACMode", []string{"heat_cool", "heat-cool"})
	var ce *CollisionError
	if !errors.As(err, &ce) {
		t.Fatalf("Constants = %v, want a *CollisionError", err)
	}
	if ce.Name != "HVACModeHeatCool" || ce.Values != [2]string{"heat-cool", "heat_cool"} {
		t.Errorf("collision = %+v", ce)
	}
}

// TestRepeatedValueIsOneConstant: a value listed twice is not a collision.
func TestRepeatedValueIsOneConstant(t *testing.T) {
	got, err := Constants("Platform", []string{"sensor", "light", "sensor"})
	if err != nil {
		t.Fatalf("Constants: %v", err)
	}
	want := []Constant{{"PlatformLight", "light"}, {"PlatformSensor", "sensor"}}
	if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] {
		t.Errorf("Constants = %v, want %v", got, want)
	}
}

// TestLeadingDigitNeedsNoGuard pins why Ident has no leading-digit rule: every
// identifier is behind a type name, so a value starting with a digit (Latin or
// not) still yields an exported identifier.
func TestLeadingDigitNeedsNoGuard(t *testing.T) {
	for _, v := range []string{"1", "2g", "٣x", "", "--"} {
		name := ConstName("Vocab", v)
		if !token.IsIdentifier(name) || !token.IsExported(name) {
			t.Errorf("ConstName(%q) = %q, not an exported identifier", v, name)
		}
	}
	if got := Ident("pm2.5"); got != "Pm25" {
		t.Errorf(`Ident("pm2.5") = %q, want "Pm25"`, got)
	}
}

// TestParticulateSizesAreInitialisms pins the PM spelling for every particulate
// size the committed vocabularies carry: PM1, PM10 and PM25 beside a lone Pm4
// is the drift a new size brings when initialisms is not extended with it.
func TestParticulateSizesAreInitialisms(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "..", "..", "data", "enums.json"))
	if err != nil {
		t.Fatal(err)
	}
	enums := map[string][]string{}
	if err := json.Unmarshal(raw, &enums); err != nil {
		t.Fatal(err)
	}
	pm := regexp.MustCompile(`^pm\d+$`)
	seen := 0
	for key, values := range enums {
		for _, v := range values {
			if !pm.MatchString(v) {
				continue
			}
			seen++
			if got, want := Ident(v), strings.ToUpper(v); got != want {
				t.Errorf("%s: Ident(%q) = %q, want %q — add it to initialisms", key, v, got, want)
			}
		}
	}
	if seen == 0 {
		t.Error("no pm<size> value in enums.json — has Home Assistant renamed them?")
	}
}
