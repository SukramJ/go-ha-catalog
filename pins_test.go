// SPDX-License-Identifier: MIT
// Copyright (C) 2026 The go-ha-catalog Authors.

package hacatalog

import (
	"bytes"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"testing"
)

// TestGofumptHasOnePin pins the formatter version to one place, the Makefile's
// GOFUMPT_VERSION, in the exact shape script/stamp.sh reads with sed. A second
// literal pin (a script or workflow running gofumpt@vX itself) drifts on the
// next bump: the regeneration's build job then formats with another gofumpt than ci.yml's
// codegen check, and every regeneration pull request fails the lint check.
func TestGofumptHasOnePin(t *testing.T) {
	raw, err := os.ReadFile("Makefile")
	if err != nil {
		t.Fatal(err)
	}
	// A Windows checkout has CRLF line ends; stamp.sh reads the file on Linux.
	raw = bytes.ReplaceAll(raw, []byte("\r\n"), []byte("\n"))
	pin := regexp.MustCompile(`(?m)^GOFUMPT_VERSION[ \t]*\??=[ \t]*(v\d[0-9.]*)$`)
	if n := len(pin.FindAll(raw, -1)); n != 1 {
		t.Fatalf("Makefile has %d GOFUMPT_VERSION lines of the shape script/stamp.sh reads, want 1", n)
	}

	// The places a pin can live: the root files, the scripts, the workflows
	// and the agent definitions. Not the whole tree: review notes may name
	// old pins, and untracked work directories (a core checkout) are not ours.
	literal := regexp.MustCompile(`gofumpt@v\d`)
	check := func(path string) {
		content, err := os.ReadFile(path) // #nosec G304 -- a file of this repository.
		if err != nil {
			t.Error(err)
			return
		}
		if loc := literal.FindIndex(content); loc != nil {
			t.Errorf("%s pins gofumpt itself (%q); take the version from the Makefile's GOFUMPT_VERSION",
				path, content[loc[0]:min(loc[1]+8, len(content))])
		}
	}
	roots, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range roots {
		if e.Type().IsRegular() {
			check(e.Name())
		}
	}
	for _, dir := range []string{".github", ".claude", "script"} {
		err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			// Go files name the pattern (this test), not a pin.
			if d.Type().IsRegular() && filepath.Ext(path) != ".go" {
				check(path)
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
}

// TestStampOnlyPatternBites guards CR-P2-sup-35/-58: the pattern both
// workflows use to let a regeneration change hacatalog.go only in its two
// stamp lines must match those lines and nothing else.
func TestStampOnlyPatternBites(t *testing.T) {
	for _, wf := range []string{".github/workflows/regenerate-on-ha-release.yml", ".github/workflows/tag-on-regen-merge.yml"} {
		raw, err := os.ReadFile(wf) // #nosec G304 -- a file of this repository.
		if err != nil {
			t.Fatal(err)
		}
		m := regexp.MustCompile(`STAMP='([^']+)'`).FindSubmatch(raw)
		if m == nil {
			t.Fatalf("%s: no STAMP pattern", wf)
		}
		stamp := regexp.MustCompile(string(m[1]))
		for line, want := range map[string]bool{
			`const SnapshotVersion = "2026.11.3"`:                  true,
			`const SnapshotRef = "2026.11.3"`:                      true,
			`const SnapshotVersion = "2026.11.3"; var x = 1`:       false,
			`const SnapshotRef = "x" + os.Getenv("HOME")`:          false,
			`func LoadMQTT() (MQTT, error) { return MQTT{}, nil }`: false,
		} {
			if got := stamp.MatchString(line); got != want {
				t.Errorf("%s: STAMP matches %q = %v, want %v", wf, line, got, want)
			}
		}
	}
}
