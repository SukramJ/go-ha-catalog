// SPDX-License-Identifier: MIT
// Copyright (C) 2026 The go-ha-catalog Authors.

package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// dataCopy copies the three files gen reads from the committed data/ into a
// temp directory and lets the caller edit the decoded enums.json first.
func dataCopy(t *testing.T, edit func(enums map[string][]string)) string {
	t.Helper()
	dir := t.TempDir()
	for _, name := range []string{"mqtt.json", "snapshot.json", "enums.json"} {
		raw, err := os.ReadFile(filepath.Join("..", "..", "data", name))
		if err != nil {
			t.Fatalf("read %s: %v", name, err)
		}
		if name == "enums.json" && edit != nil {
			enums := map[string][]string{}
			if err := json.Unmarshal(raw, &enums); err != nil {
				t.Fatalf("decode enums.json: %v", err)
			}
			edit(enums)
			if raw, err = json.Marshal(enums); err != nil {
				t.Fatalf("encode enums.json: %v", err)
			}
		}
		if err := os.WriteFile(filepath.Join(dir, name), raw, 0o600); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
	}
	return dir
}

func runGen(t *testing.T, dataDir string) (code int, out, stdout, stderr string) {
	t.Helper()
	out = filepath.Join(t.TempDir(), "gen_vocab.go")
	var so, se bytes.Buffer
	code = run([]string{"-data", dataDir, "-out", out}, &so, &se)
	return code, out, so.String(), se.String()
}

// TestCommittedDataReproducesGenVocab pins that gen_vocab.go is exactly what
// script/gen makes of the committed data/ — the CI codegen check, as a test.
func TestCommittedDataReproducesGenVocab(t *testing.T) {
	code, out, _, stderr := runGen(t, filepath.Join("..", "..", "data"))
	if code != 0 {
		t.Fatalf("gen exited %d: %s", code, stderr)
	}
	got, err := os.ReadFile(out) // #nosec G304 -- a temp path of this test.
	if err != nil {
		t.Fatal(err)
	}
	want, err := os.ReadFile(filepath.Join("..", "..", "gen_vocab.go"))
	if err != nil {
		t.Fatal(err)
	}
	// A Windows checkout may carry CRLF (core.autocrlf); the generator
	// writes LF. The content is what is pinned, not the line ending.
	want = bytes.ReplaceAll(want, []byte("\r\n"), []byte("\n"))
	if !bytes.Equal(got, want) {
		t.Error("gen_vocab.go is stale — run 'make generate'")
	}
}

// TestMissingVocabularyFails: a vocabulary the extractor failed to write must
// stop the regeneration, not drop a Go type with exit 0.
func TestMissingVocabularyFails(t *testing.T) {
	dir := dataCopy(t, func(enums map[string][]string) { delete(enums, "hvac_mode") })
	code, out, _, stderr := runGen(t, dir)
	if code == 0 || !strings.Contains(stderr, `hvac_mode`) {
		t.Errorf("gen exited %d, stderr %q; want non-zero naming hvac_mode", code, stderr)
	}
	if _, err := os.Stat(out); !os.IsNotExist(err) {
		t.Errorf("gen wrote %s despite the failure", out)
	}
}

// TestUnknownVocabularyFails: a vocabulary the extractor added to enums.json
// without a vocab.List entry would ship its values with no Go type and exit 0,
// the inverse of the missing case above.
func TestUnknownVocabularyFails(t *testing.T) {
	dir := dataCopy(t, func(enums map[string][]string) { enums["siren_tone"] = []string{"a", "b"} })
	code, _, _, stderr := runGen(t, dir)
	if code == 0 || !strings.Contains(stderr, `siren_tone`) {
		t.Errorf("gen exited %d, stderr %q; want non-zero naming siren_tone", code, stderr)
	}
}

// TestCollisionFails: two values sharing an identifier stop the run.
func TestCollisionFails(t *testing.T) {
	dir := dataCopy(t, func(enums map[string][]string) {
		enums["hvac_mode"] = append(enums["hvac_mode"], "heat-cool")
	})
	code, _, _, stderr := runGen(t, dir)
	if code == 0 || !strings.Contains(stderr, "HVACModeHeatCool") {
		t.Errorf("gen exited %d, stderr %q; want non-zero naming HVACModeHeatCool", code, stderr)
	}
}

// TestUnreadableDataFails covers the read and decode errors and the flags.
func TestUnreadableDataFails(t *testing.T) {
	if code, _, _, _ := runGen(t, t.TempDir()); code == 0 {
		t.Error("gen succeeded on an empty data directory")
	}
	dir := dataCopy(t, nil)
	if err := os.WriteFile(filepath.Join(dir, "mqtt.json"), []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	if code, _, _, stderr := runGen(t, dir); code == 0 || !strings.Contains(stderr, "mqtt.json") {
		t.Errorf("broken mqtt.json: exit %d, stderr %q", code, stderr)
	}
	var so, se bytes.Buffer
	if code := run([]string{"-bogus"}, &so, &se); code == 0 {
		t.Error("an unknown flag exited 0")
	}
}

// TestSnapshotStampIsChecked: gen writes the version into gen_vocab.go's
// header, so a stamp outside the CalVer and git-describe shapes stops it. The
// shapes are the strict pair script/extract.py writes and script/stamp.sh
// checks: a plain release CalVer and a ref of at most 64 characters.
func TestSnapshotStampIsChecked(t *testing.T) {
	ref64 := "2026.10.4-" + strings.Repeat("a", 54)
	for _, snap := range []string{
		`{"version":"2026.10.4","ref":"2026.10.4-3-gabc1234-dirty"}`,
		`{"version":"2026.10.4","ref":""}`,
		`{"version":"2026.10.4","ref":"` + ref64 + `"}`,
	} {
		dir := dataCopy(t, nil)
		writeSnapshot(t, dir, snap)
		if code, _, _, stderr := runGen(t, dir); code != 0 {
			t.Errorf("%s: exit %d, %s", snap, code, stderr)
		}
	}
	for _, snap := range []string{
		`{"version":"2026.10.4 x","ref":"2026.10.4"}`,
		`{"version":"2026.10.4\nx","ref":"2026.10.4"}`,
		`{"version":"","ref":"2026.10.4"}`,
		`{"version":"2026.10.4","ref":"a\"b"}`,
		`{"version":"2026.10.4","ref":"tags/2026.10.4"}`,
		`{"version":"2026.10.4","ref":"-x"}`,
		`{"version":"2026.12.0.dev0","ref":""}`,
		`{"version":"2026.11.0b3","ref":"2026.11.0b3"}`,
		`{"version":"2026.11.0rc1","ref":""}`,
		`{"version":"2026.10.4","ref":"` + ref64 + `a"}`,
	} {
		dir := dataCopy(t, nil)
		writeSnapshot(t, dir, snap)
		if code, _, _, stderr := runGen(t, dir); code == 0 || !strings.Contains(stderr, "snapshot.json") {
			t.Errorf("%s: exit %d, stderr %q; want a refusal", snap, code, stderr)
		}
	}
}

func writeSnapshot(t *testing.T, dir, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, "snapshot.json"), []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}
