// SPDX-License-Identifier: MIT
// Copyright (C) 2026 go-ha-catalog authors.

package hacatalog

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"testing"
)

// TestGofumptHasOnePin pins the formatter version to one place, the Makefile's
// GOFUMPT_VERSION, in the exact shape script/stamp.sh reads with sed. A second
// literal pin (a script or workflow running gofumpt@vX itself) drifts on the
// next bump: the publish job then formats with another gofumpt than ci.yml's
// codegen check, and every regeneration pull request fails the lint check.
func TestGofumptHasOnePin(t *testing.T) {
	raw, err := os.ReadFile("Makefile")
	if err != nil {
		t.Fatal(err)
	}
	pin := regexp.MustCompile(`(?m)^GOFUMPT_VERSION[ \t]*\??=[ \t]*(v[0-9][0-9.]*)$`)
	if n := len(pin.FindAll(raw, -1)); n != 1 {
		t.Fatalf("Makefile has %d GOFUMPT_VERSION lines of the shape script/stamp.sh reads, want 1", n)
	}

	literal := regexp.MustCompile(`gofumpt@v[0-9]`)
	err = filepath.WalkDir(".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			switch d.Name() {
			// History (review notes) may name old pins; .venv and held/ are
			// untracked.
			case ".git", ".venv", "notes", "held", "data":
				return filepath.SkipDir
			}
			return nil
		}
		if filepath.Ext(path) == ".go" {
			return nil // this file names the pattern, not a pin
		}
		content, err := os.ReadFile(path) // #nosec G304 -- a walk of this repository.
		if err != nil {
			return err
		}
		if loc := literal.FindIndex(content); loc != nil {
			t.Errorf("%s pins gofumpt itself (%q); take the version from the Makefile's GOFUMPT_VERSION",
				path, content[loc[0]:min(loc[1]+8, len(content))])
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
