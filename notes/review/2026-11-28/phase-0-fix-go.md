# Phase 0 — fixes, Go side (go-ha-catalog)

Implementer report, 2026-11-29. Branch `review/p0`, from `e93d8fa`; seven
commits `42b11ef`..`5f79957`, not pushed. Scope: the Go rows of the phase-0
fix wave (decision 16); the workflows, `script/extract.py`,
`script/regenerate.sh`, `script/next-version.sh` and `NOTICE.md` are the
coordinator's. `make check` and a repository-wide lint were not run
(`CLAUDE.md`, Sub-Agent Delegation); the targeted runs are listed at the end.
Held rows are in `held/phase-0-fix-held.md`.

## Dispositions

| ID | Disposition | Test or guard |
| --- | --- | --- |
| CR-P0-gen-03 | fixed `42b11ef` (gen), `29d8c5a` (hadiff) | `script/internal/vocab` holds the one naming rule for gen and hadiff. **gen fails** on two distinct values mapping to one identifier (`*vocab.CollisionError`, exit 1) instead of keeping the first: deterministic disambiguation (a suffix) would make a constant's name depend on which other values exist, so a later addition could still re-point it, and at the pin there is no collision, so failing costs nothing today and forces a human naming decision when it happens. **hadiff** compares generated constants by name and value: a re-valued constant (`changed`) is breaking, a catalog with a collision is exit 3. The Platforms list goes through the same rule (collision fails; a repeated platform is listed once). Guards: `TestCollisionIsAnError`, `TestRepeatedValueIsOneConstant` (vocab); `TestCollisionFails` (gen); `TestChangedConstantIsBreaking`, `TestCollisionIsAnError` (hadiff); both fuzz targets now accept a collision only as a refusal; the two phase-0 crashers are committed as regression seeds in `script/gen/testdata/fuzz/FuzzAdditiveKeepsConstants/` (red at `e93d8fa` per the verifier, green now) |
| CR-P0-gen-22 | fixed `29d8c5a` | Removed data-only facts are **breaking** (no separate verdict: in v0 breaking already means a minor bump, and decision 11 puts every tag behind the owner, so a second verdict would gate nothing extra). A fact is an object key in any table, a member of a scalar list (a unit, a state class), a table file, or a `required` flag (a flip either way). Scalars other than `required` (defaults, icons, precision, feature bits) may change and stay additive, as before. Listed in the new JSON field `removed_data`. Red tests: `TestRemovedSchemaKeyIsBreaking`, `TestRequiredFlipIsBreaking` (the 2026.11 `components` case), `TestRemovedUnitIsBreaking` (list member and `ambiguous_units` key), `TestRemovedTableIsBreaking`; additive kept by `TestTableChangeWithoutVocabularyChange`. Bite proof: with `removed_data` emptied and `changed` ignored, seven hadiff tests fail |
| CR-P0-gen-04 | fixed `42b11ef` | The leading-digit guard is gone; `vocab.Ident` documents that its result is only used behind a type name (`vocab.ConstName`). `TestLeadingDigitNeedsNoGuard` (Latin and Arabic-Indic digits, empty value) |
| CR-P0-test-05 | fixed `436573d` | `make fuzz-smoke` (every `Fuzz*` in `FUZZ_PKGS`, 10 s each) and `make fuzz` (`FUZZTIME`, default 5m), go-modbus's recipe; `FUZZ_PKGS ?= ./script/gen`. The CI step is the coordinator's |
| CR-P0-test-06 | fixed `29d8c5a`, `7b2ea91`, `e5fb178` | hadiff `main` → `run(args, stdout, stderr) int`: `TestRunExitCodesAndJSON` (exit 0/1/2, verdict/bump, the exact JSON key set, lists never `null`), `TestRunErrorsExitThreeWithoutJSON`, `TestRunTextNamesTheChange`; `treesDiffer`'s file-set branch `TestAddedTableIsAChange`; real `data/` against itself `TestCommittedCatalogIsIdenticalToItself`. gen `main` → `run`: a missing vocabulary now **fails** (exit 1, names the key, writes nothing) instead of warning — `TestMissingVocabularyFails` (bite proof: red with the old `continue`); `TestCommittedDataReproducesGenVocab`, `TestUnreadableDataFails`. `TestReadDirAndFSShowTheSameFiles` at the root. Not reachable: gen's `.broken` dump (no input makes the fixed templates unformattable) |
| CR-P0-doc-10 | fixed `436573d` (Makefile); rest → coordinator | `make regenerate` now ends with `$(GOFUMPT) -w hacatalog.go gen_vocab.go`, like `make generate`. `script/regenerate.sh:64` still runs `gofmt`; the workflow calls the script directly, so the coordinator should switch that line to `gofumpt` |
| CR-P0-doc-11 | docs `5f79957` | PATH note under "Commands" in `CLAUDE.md` and a new "Development" section in `README.md` |
| CR-P0-doc-20 | docs `5f79957` | `CLAUDE.md` "Versioning and release" and `README.md` "Versioning": in v0 a breaking change bumps the minor; the gate is the consumers' auto-merge exclusion and the tag approval of decision 11 once it exists. "ten consumers" at `CLAUDE.md:32` (was `:26`) and `hacatalog.go:11` |
| CR-P0-sup-34 | fixed `436573d` | `GOFUMPT_VERSION ?= v0.11.0`, `GOLANGCI_LINT_VERSION ?= v2.14.0` (the pins of `ci.yml`'s lint job, read at `e93d8fa`), used by `make setup`. Making CI install through these variables (one source) is the coordinator's |
| CR-P0-sup-01, CR-P0-data-50 | not mine → phase 1 G (decision 14) | — |
| CR-P0-gen-02, -gen-08, -gen-20 (extractor half), -sup-35, -test-20, every workflow/settings `sup` row | not mine → coordinator | gen-20's Go half (gen fails on a missing vocabulary) is done under test-06 |

## Interface for the coordinator

`script/hadiff` (build as before: `go build -o /tmp/hadiff ./script/hadiff`).

| Exit | Verdict (`.verdict`) | Bump (`.bump`) | When |
| --- | --- | --- | --- |
| 0 | `identical` | `none` | no table file differs (snapshot.json ignored) |
| 1 | `additive` | `minor` | new constants, or tables changed without a removed fact |
| 2 | `breaking` | `major` | `removed`, `changed` or `removed_data` non-empty |
| 3 | — | — | usage error, unreadable/invalid JSON, or an identifier collision in either catalog; **stdout is empty**, the reason is on stderr |

- JSON fields (always all seven; lists are `[]`, never `null`):
  `verdict`, `bump`, `added`, `removed`, `changed`, `removed_data`,
  `data_changed`. `added`/`removed` entries are `Name = "value"` of the
  generated constant (they were `vocabulary/value`); `changed` entries
  `Name: "old" -> "new"`; `removed_data` entries `file.json: path removed`,
  `file.json: path[] "value" removed`, `file.json: path.required flipped
  true -> false`, `file.json: file removed`.
- The `bump` values are unchanged, so `next-version.sh` needs no change;
  `major` now also covers re-valued constants and removed data facts.
- **Gate on the exit code, not only on `jq .bump`:** both workflows run
  hadiff under `set +e` and read `.bump`; on exit 3 the JSON file is empty,
  `jq -r .bump` prints nothing and exits 0, so the step must fail when the
  exit code is 3 (or when `bump` is empty).
- `script/gen` exits 1 (and writes nothing) on a missing vocabulary, an
  identifier collision or a snapshot stamp outside the CalVer/`git describe`
  shapes; `regenerate.sh` stops there under `set -e`.

New make targets: `fuzz-smoke` (CI smoke, ~10 s per target, two targets
today), `fuzz` (`FUZZTIME`, default `5m`); `setup` now pinned via
`GOFUMPT_VERSION`/`GOLANGCI_LINT_VERSION`.

## Commands run (HEAD `5f79957`)

| Command | Exit |
| --- | --- |
| `CGO_ENABLED=1 GOMAXPROCS=2 go test -race -count=1 -p 2 . ./script/...` | 0 |
| `go vet . ./script/...` | 0 |
| `gofumpt -l .` (v0.12.0 local; empty) | 0 |
| `golangci-lint run --concurrency=2 . ./script/gen/... ./script/hadiff/... ./script/internal/...` (the packages touched, which are all Go packages here) | 0 |
| `make generate` then `git status --porcelain` (empty: `gen_vocab.go` byte-identical) | 0 |
| `GOMAXPROCS=2 make fuzz-smoke` (2 targets × 10 s) | 0 |

# Phase 0 — fixes, held rows (go-ha-catalog)

Not committed until the pull request that carries the fix merges. Go side,
implementer, 2026-11-29.

| ID | Disposition | Test or guard |
| --- | --- | --- |
| CR-P0-gen-07 (survivor of gen-21) | fixed `40bfed0` (Go side; commit message neutral: "validate snapshot stamps") | `script/gen` checks `snapshot.json` before the version reaches the `// Code generated … from Home Assistant %s` header: version `^\d{4}\.\d{1,2}\.\d+((b|rc)\d+|\.dev\d+)?$`, ref `^[0-9A-Za-z][0-9A-Za-z._-]{0,127}$` (empty ref allowed, the stamp falls back to the version); otherwise exit 1, nothing written. `TestSnapshotStampIsChecked` (accepts `2026.10.4-3-gabc1234-dirty`, `2026.12.0.dev0`, `2026.11.0b3`; refuses a space, a newline, `"`, `/`, a leading `-`, an empty version) — bite proof: red with the check disabled. `TestSnapshotStampsAreWellFormed` (root) pins the same shapes for the stamped `SnapshotVersion`/`SnapshotRef`. **Coordinator:** `script/regenerate.sh:52-61` still `sed`s the raw values; it should apply the same two patterns before stamping (or run gen first — gen now refuses a bad stamp, and `regenerate.sh` runs gen at `:48`, before the `sed` at `:60-61`, so under `set -e` a bad stamp already stops the script before the `sed`; the pattern check in the script is then belt and braces) |
