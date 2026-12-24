// SPDX-License-Identifier: MIT
// Copyright (C) 2026 The go-ha-catalog Authors.

package hacatalog

import (
	"reflect"
	"slices"
	"testing"
)

// TestLoadResultsShareNothing pins that every Load* hands out the caller's own
// copy: no map, slice or pointer of one result is reachable from another. The
// tables are linked by several libraries in one process (go-hamqtt and
// go-hamapping both call LoadMQTT), so a shared cache lets one library's write
// corrupt the other's view, and a concurrent one is a data race. The walk is
// by reflection, so a field added to a table type without a clone fails here.
func TestLoadResultsShareNothing(t *testing.T) {
	twice := func(name string, load func() (any, error)) {
		t.Helper()
		a, errA := load()
		b, errB := load()
		if errA != nil || errB != nil {
			t.Fatalf("%s: %v / %v", name, errA, errB)
		}
		if shared := sharedRefs(reflect.ValueOf(a), reflect.ValueOf(b), name); len(shared) > 0 {
			t.Errorf("two %s results share %d references, e.g. %s", name, len(shared), shared[0])
		}
	}
	twice("LoadMQTT", func() (any, error) { return LoadMQTT() })
	twice("LoadRelations", func() (any, error) { return LoadRelations() })
	twice("LoadUnits", func() (any, error) { return LoadUnits() })
	twice("LoadSensor", func() (any, error) { return LoadSensor() })
	twice("LoadDeviceClasses", func() (any, error) { return LoadDeviceClasses() })
	twice("LoadIcons", func() (any, error) { return LoadIcons() })
	twice("LoadFeatures", func() (any, error) { return LoadFeatures() })
	twice("LoadEnums", func() (any, error) { return LoadEnums() })
}

// sharedRefs walks a and b in parallel and names every non-empty map, slice or
// non-nil pointer that both reach at the same address.
func sharedRefs(a, b reflect.Value, path string) []string {
	if a.Kind() != b.Kind() {
		return nil
	}
	var out []string
	switch a.Kind() {
	case reflect.Interface:
		if !a.IsNil() && !b.IsNil() {
			out = append(out, sharedRefs(a.Elem(), b.Elem(), path)...)
		}
	case reflect.Pointer:
		if a.IsNil() || b.IsNil() {
			return nil
		}
		if a.Pointer() == b.Pointer() {
			return []string{path}
		}
		out = append(out, sharedRefs(a.Elem(), b.Elem(), path)...)
	case reflect.Struct:
		for i := range a.NumField() {
			out = append(out, sharedRefs(a.Field(i), b.Field(i), path+"."+a.Type().Field(i).Name)...)
		}
	case reflect.Map:
		if a.Len() == 0 || b.Len() == 0 {
			return nil
		}
		if a.Pointer() == b.Pointer() {
			return []string{path}
		}
		iter := a.MapRange()
		for iter.Next() {
			if bv := b.MapIndex(iter.Key()); bv.IsValid() {
				out = append(out, sharedRefs(iter.Value(), bv, path+"["+iter.Key().String()+"]")...)
			}
		}
	case reflect.Slice:
		if a.Len() == 0 || b.Len() == 0 {
			return nil
		}
		if a.Pointer() == b.Pointer() {
			return []string{path}
		}
		for i := range min(a.Len(), b.Len()) {
			out = append(out, sharedRefs(a.Index(i), b.Index(i), path)...)
		}
	default:
	}
	return out
}

// TestMutatingAResultDoesNotReachTheNextCall is the consumer's view of the
// same fact, on the table every consumer reads.
func TestMutatingAResultDoesNotReachTheNextCall(t *testing.T) {
	m, err := LoadMQTT()
	if err != nil {
		t.Fatal(err)
	}
	delete(m.Platforms, "sensor")
	m.SupportedComponents[0] = "hacked"
	m.Platforms["switch"].Keys["availability_mode"].Allowed[0] = "hacked"

	again, err := LoadMQTT()
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := again.Platforms["sensor"]; !ok {
		t.Error("deleting a platform from one LoadMQTT result removed it from the next")
	}
	if again.SupportedComponents[0] == "hacked" {
		t.Error("a write to SupportedComponents reached the next LoadMQTT")
	}
	if slices.Contains(again.Platforms["switch"].Keys["availability_mode"].Allowed, "hacked") {
		t.Error("a write to a schema key's Allowed reached the next LoadMQTT")
	}

	p := Platforms()
	p[0] = "hacked"
	if Platforms()[0] == "hacked" {
		t.Error("a write to Platforms() reached the next call")
	}
}
