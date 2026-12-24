// SPDX-License-Identifier: MIT
// Copyright (C) 2026 The go-ha-catalog Authors. Portions derived from Home Assistant Core, Copyright The Home Assistant Authors, Apache-2.0.

package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"sukramj.dev/go-ha-catalog/script/internal/vocab"
)

// values splits a fuzz input into a vocabulary: one value per line. A value
// with a newline is not representable, which costs nothing — Home Assistant's
// vocabularies hold none.
func values(raw string) []string {
	if raw == "" {
		return nil
	}
	return strings.Split(raw, "\n")
}

// seedEnums adds every committed vocabulary as a seed, so the fuzzer starts
// from the real shapes (snake_case, initialisms, digits).
func seedEnums(f *testing.F, add func(vocabulary string)) {
	f.Helper()
	raw, err := os.ReadFile(filepath.Join("..", "..", "data", "enums.json"))
	if err != nil {
		f.Fatalf("read enums.json: %v", err)
	}
	enums := map[string][]string{}
	if err := json.Unmarshal(raw, &enums); err != nil {
		f.Fatalf("decode enums.json: %v", err)
	}
	for _, v := range vocab.List {
		add(strings.Join(enums[v.Key], "\n"))
	}
}

// generated runs the generator's steps for one vocabulary the way main does
// (vocab.Constants, writeType, then gofmt) and returns the constants it
// declared, name to value, and the keys of the valid<Name> map. It returns the
// collision error when the generator refuses the vocabulary, and fails the
// test when the output is not Go.
func generated(t *testing.T, name string, vals []string) (consts map[string]string, valid map[string]bool, err error) {
	t.Helper()
	list, err := vocab.Constants(name, vals)
	if err != nil {
		return nil, nil, err
	}
	var b bytes.Buffer
	b.WriteString("package hacatalog\n\n")
	writeType(&b, name, "doc", list)
	src, err := format.Source(b.Bytes())
	if err != nil {
		t.Fatalf("writeType(%q) is not Go: %v", vals, err)
	}
	file, err := parser.ParseFile(token.NewFileSet(), "gen.go", src, 0)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	consts = map[string]string{}
	valid = map[string]bool{}
	for _, decl := range file.Decls {
		gd, ok := decl.(*ast.GenDecl)
		if !ok {
			continue
		}
		for _, spec := range gd.Specs {
			vs, ok := spec.(*ast.ValueSpec)
			if !ok {
				continue
			}
			switch gd.Tok {
			case token.CONST:
				lit, ok := vs.Values[0].(*ast.BasicLit)
				if !ok {
					t.Fatalf("constant %s is not a literal", vs.Names[0].Name)
				}
				v, err := strconv.Unquote(lit.Value)
				if err != nil {
					t.Fatalf("constant %s: %v", vs.Names[0].Name, err)
				}
				consts[vs.Names[0].Name] = v
			case token.VAR:
				cl, ok := vs.Values[0].(*ast.CompositeLit)
				if !ok {
					continue
				}
				for _, elt := range cl.Elts {
					kv := elt.(*ast.KeyValueExpr)
					valid[kv.Key.(*ast.Ident).Name] = true
				}
			default:
			}
		}
	}
	return consts, valid, nil
}

// collides reports whether err is the generator's refusal and two of vals
// really do share the identifier it names.
func collides(t *testing.T, err error, name string, vals []string) {
	t.Helper()
	var ce *vocab.CollisionError
	if !errors.As(err, &ce) {
		t.Fatalf("generator failed with %v, want a *vocab.CollisionError", err)
	}
	if ce.Values[0] == ce.Values[1] ||
		vocab.ConstName(name, ce.Values[0]) != ce.Name || vocab.ConstName(name, ce.Values[1]) != ce.Name ||
		!slices.Contains(vals, ce.Values[0]) || !slices.Contains(vals, ce.Values[1]) {
		t.Fatalf("collision %v is not a collision of %q", ce, vals)
	}
}

// FuzzWriteType pins that whatever values the extractor writes into
// enums.json, script/gen either refuses them with a real identifier collision
// or emits Go that parses, declares each constant once as an exported
// identifier, lists exactly the declared constants as valid, and keeps every
// value.
func FuzzWriteType(f *testing.F) {
	seedEnums(f, func(v string) { f.Add(v) })
	f.Add("")
	f.Add("pm2.5\npm25\nPM25")
	f.Add("1\n2\n٣")
	f.Add("µg/m³\nμg/m³")

	f.Fuzz(func(t *testing.T, raw string) {
		vals := values(raw)
		consts, valid, err := generated(t, "Vocab", vals)
		if err != nil {
			collides(t, err, "Vocab", vals)
			return
		}
		for name := range consts {
			if !token.IsIdentifier(name) || !token.IsExported(name) {
				t.Errorf("constant %q is not an exported identifier", name)
			}
			if !valid[name] {
				t.Errorf("constant %s missing from validVocab", name)
			}
		}
		if len(valid) != len(consts) {
			t.Errorf("validVocab has %d keys, %d constants", len(valid), len(consts))
		}
		kept := map[string]bool{}
		for _, v := range consts {
			kept[v] = true
		}
		for _, v := range vals {
			if !kept[v] {
				t.Errorf("value %q dropped", v)
			}
		}
	})
}

// FuzzAdditiveKeepsConstants pins the contract between script/gen and
// script/hadiff: values added to a vocabulary are "additive" to
// hadiff. That is only safe if every constant the old
// catalog declared still exists in the new one with the same value — otherwise
// a patch release silently changes what a constant means or what Valid
// accepts. Where an added value would collide with an old one, the generator
// must refuse the new catalog instead.
func FuzzAdditiveKeepsConstants(f *testing.F) {
	seedEnums(f, func(v string) { f.Add(v, "") })
	f.Add("power\nenergy", "apparent_power")
	f.Add("heat\ncool", "heat_cool")

	f.Fuzz(func(t *testing.T, oldRaw, extra string) {
		oldVals := values(oldRaw)
		newVals := append(values(oldRaw), values(extra)...)
		oldConsts, _, err := generated(t, "Vocab", oldVals)
		if err != nil {
			collides(t, err, "Vocab", oldVals)
			return
		}
		newConsts, _, err := generated(t, "Vocab", newVals)
		if err != nil {
			collides(t, err, "Vocab", newVals)
			return
		}
		for name, v := range oldConsts {
			got, ok := newConsts[name]
			switch {
			case !ok:
				t.Errorf("additive change %q + %q removed constant %s (%q)", oldVals, values(extra), name, v)
			case got != v:
				t.Errorf("additive change %q + %q changed constant %s from %q to %q", oldVals, values(extra), name, v, got)
			}
		}
	})
}
