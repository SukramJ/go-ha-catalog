// SPDX-License-Identifier: MIT
// Copyright (C) 2026 go-ha-catalog authors.

package main

import (
	"bytes"
	"encoding/json"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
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

// quiet sends writeType's collision warnings to the null device for the
// duration of a fuzz run; millions of them would bury the fuzzer's output.
func quiet(f *testing.F) {
	f.Helper()
	null, err := os.OpenFile(os.DevNull, os.O_WRONLY, 0)
	if err != nil {
		f.Fatalf("open %s: %v", os.DevNull, err)
	}
	saved := os.Stderr
	os.Stderr = null
	f.Cleanup(func() {
		os.Stderr = saved
		_ = null.Close()
	})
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
	for _, v := range vocabs {
		add(strings.Join(enums[v.key], "\n"))
	}
}

// generated runs writeType the way main does (writeType, then gofmt) and
// returns the constants it declared, name to value, and the keys of the
// valid<Name> map. It fails the test when the output is not Go.
func generated(t *testing.T, name string, vals []string) (consts map[string]string, valid map[string]bool) {
	t.Helper()
	var b bytes.Buffer
	b.WriteString("package hacatalog\n\n")
	writeType(&b, name, "doc", vals)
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
	return consts, valid
}

// FuzzWriteType pins that whatever values the extractor writes into
// enums.json, script/gen emits Go that compiles, declares each constant once
// as an exported identifier, lists exactly the declared constants as valid,
// and drops a value only when its identifier collides with a kept one.
func FuzzWriteType(f *testing.F) {
	quiet(f)
	seedEnums(f, func(v string) { f.Add(v) })
	f.Add("")
	f.Add("pm2.5\npm25\nPM25")
	f.Add("1\n2\n٣")
	f.Add("µg/m³\nμg/m³")

	f.Fuzz(func(t *testing.T, raw string) {
		vals := values(raw)
		consts, valid := generated(t, "Vocab", vals)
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
				if _, ok := consts["Vocab"+ident(v)]; !ok {
					t.Errorf("value %q dropped without a colliding constant", v)
				}
			}
		}
	})
}

// FuzzAdditiveKeepsConstants pins the contract between script/gen and
// script/hadiff: hadiff calls a regeneration "additive" (a minor bump that
// consumers auto-merge) when no value disappeared from a vocabulary
// (hadiff/main.go, load and diff). That is only safe if every constant the
// old catalog declared still exists in the new one with the same value —
// otherwise a minor bump silently changes what a constant means or what
// Valid accepts.
func FuzzAdditiveKeepsConstants(f *testing.F) {
	quiet(f)
	seedEnums(f, func(v string) { f.Add(v, "") })
	f.Add("power\nenergy", "apparent_power")
	f.Add("heat\ncool", "heat_cool")

	f.Fuzz(func(t *testing.T, oldRaw, extra string) {
		oldVals := values(oldRaw)
		newVals := append(values(oldRaw), values(extra)...)
		oldConsts, _ := generated(t, "Vocab", oldVals)
		newConsts, _ := generated(t, "Vocab", newVals)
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
