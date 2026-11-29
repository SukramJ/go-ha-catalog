# Phase 0 — mechanical evidence (go-ha-catalog)

- **Code:** baseline `af2e23b`; every guard ran on branch `review/p0` at
  HEAD `038ac4d` (one notes-only commit on top), HEAD unchanged before
  and after every guard. The fuzz file `script/gen/fuzz_test.go` was added
  to the working tree after the guards (uncommitted); `go test ./script/gen`
  passes with it (seeds only).
- **Toolchain:** go1.27.4 linux/amd64 (`go.mod` go 1.27.4), gofumpt
  v0.12.0, golangci-lint 2.14.0, govulncheck v1.8.0 (scanner); Python
  3.14.2 (pyenv) for the extractor, core asks `>=3.14.2`
  (`pyproject.toml:24` at the tag; CI uses `.python-version` = 3.14.9).
- **Home Assistant core:** tag `2026.10.4` = commit `357cae5c`, fetched
  shallowly into the session scratchpad and exported with `git archive`
  (no `.git` in or above the export); venv and pip cache in the
  scratchpad; `GH_TOKEN`/`GITHUB_TOKEN` unset for the run.
- **Date:** 2026-11-28. Guards 23:20:27–23:27:43 (sequential, one job at
  a time); fuzzing 23:31:07–23:38:30, `-parallel 2`.
- **Machine:** 5 cores; a go-modbus phase-0 agent ran heavy jobs in
  parallel, the threat-model agent read-only.

## Guards

| Guard | Exit | Duration | Summary |
| --- | --- | --- | --- |
| `make check` (first try) | 2 | 1 s | environment: `~/go/bin` not on `PATH`, `gofumpt: command not found` in `fmt-check`; the target fails loudly (good), see CR-P0-doc-11 |
| `make check` | 0 | 18 s | vet clean; gofumpt clean; golangci-lint **0 issues**; race tests: root `ok` 1.25 s, `script/hadiff` `ok` 1.14 s, `script/gen` no test files |
| `make test-cover` | 0 | 5 s | root 23.3 % (the 51 generated `String`/`Valid` at 0 %, the hand-written accessors 100 % except below), `script/hadiff` 44.8 %, `script/gen` 0.0 %; total 24.1 %. Reading below |
| `govulncheck ./...` | 0 | 3 s | **No vulnerabilities found** (no module dependencies; stdlib of go1.27.4) |
| `GOARCH=386 go test -count=1 ./...` | 0 | 3 s | root `ok`, `script/hadiff` `ok` |
| `make generate` | 0 | 1 s | `wrote gen_vocab.go (48885 bytes)`, no collision warning; `git status --porcelain` **empty** |
| `make regenerate HA_CORE=<export of 2026.10.4>` | 0 | 325 s | venv + `pip install -r requirements.txt` + paho; extractor: `Home Assistant 2026.10.4 (2026.10.4)`, nine files; gen; stamp; race tests `ok`. **`data/`, `hacatalog.go`, `gen_vocab.go` byte-identical** to HEAD (`git diff --quiet HEAD`, porcelain empty); nothing to restore. No `  ! ` (skip) line from the extractor |

CI evidence beside the local run (`gh run list --workflow
regenerate-on-ha-release.yml`, last 60): 35 success, 25 failure; **every
scheduled run since 2026-11-05 failed** (24 in a row, first
`42033538809` at core `2026.11.0`, last `46153344391` at `2026.11.3`),
see CR-P0-sup-01.

## Error-path coverage (from `coverage.out` of `make test-cover`)

Blocks no test reaches, hand-written code only:

- **`hacatalog.go`:** `ReadDir` (`:54-56`) and `FS` (`:59`) never called
  by a test; `table.get`'s read error (`:206-208`) and decode error
  (`:210-211`) are unreachable with the committed embed by construction
  (every name is a literal, every file is valid JSON; the tests decode
  each table).
- **`script/hadiff`:** `main` entirely (`:45-120`): the flag check
  (`:51-54`), the exit-code contract (`:84-92`, 0/1/2/3, which the
  workflows read), the JSON output (`:94-101`); `load`'s read errors
  (`:129-131`, `:137-139`); `treesDiffer` — the **changed file set**
  branch (`:171-173`: a data file added or removed counts as data
  change) and its read errors (`:164-170`, `:175-182`); `catalogFiles`'s
  `ReadDir` error (`:192-194`); `readJSON` read error (`:208-211`);
  `fatal` (`:215-218`).
- **`script/gen`:** no test at the baseline. Uncovered: `ident`'s
  empty-result (`:96-98`) and leading-digit (`:101-103`) branches,
  `main`'s missing-vocabulary warning (`:150-153`), the `.broken` dump on
  a `go/format` failure (`:157-164`), the collision skip in `writeType`
  (`:189-192`, `:204-206`). With the new fuzz file `writeType` and `ident`
  are exercised; `main` stays uncovered.

## Fuzz

Decision per decode path:

- **`hacatalog.Load*` / `ReadFile` / `FS`:** decode only the files
  embedded at build time (`hacatalog.go:44-45`, `:202-213`); a consumer
  cannot hand them another `fs.FS` or other bytes. Not reachable with
  hostile input — **no target**.
- **`script/hadiff` `load`/`readJSON`:** `encoding/json` into
  `[]string`/`map[string][]string`, then set operations; nothing of ours
  between bytes and types to fuzz. **No target**; its gaps are logic
  (CR-P0-gen-03) and tests (CR-P0-test-06).
- **`script/gen` `writeType`/`ident`:** reads extractor output and writes
  Go source that every consumer compiles. Worth a standing target — two
  added in `script/gen/fuzz_test.go` (SPDX header, seeds: all 27 committed
  vocabularies from `data/enums.json` plus hand seeds):

| Target | Property | Run | Result |
| --- | --- | --- | --- |
| `FuzzWriteType` | output passes `go/format` and parses; every constant an exported identifier; `valid<T>` lists exactly the constants; a value is dropped only when its identifier collides with a kept one | 300 s, `-parallel 2` | **ok** (exec count not printed without `-v`) |
| `FuzzAdditiveKeepsConstants` | when hadiff's rule sees no removal (new ⊇ old), every old constant survives with the same value | stopped at failure after 128 s (most of it the baseline pass) | **fail**: `["0"] + ["\x000  "]` changes `VocabN0` from `"0"` to `"\x000  "`; realistic replay: `["heat_cool"] + ["heat-cool"]` changes `VocabHeatCool` from `"heat_cool"` to `"heat-cool"` — CR-P0-gen-03 |

Crash seeds are kept, not committed (a committed failing seed turns
`go test` red): `held/phase-0-fuzz-seeds/script/gen/testdata/fuzz/FuzzAdditiveKeepsConstants/{47ee99290b424e3a,realistic-heat-cool}`.
No `make` target added: the Makefile has no fuzz target to extend and
CI no fuzz job, and the additive target is red until CR-P0-gen-03 is
decided — proposed as CR-P0-test-05.

## Findings

| ID | Severity | Status | Finding |
| --- | --- | --- | --- |
| CR-P0-sup-01 | **medium** | open | **The catalog has been stuck at 2026.10.4 for 24 days.** `regenerate-on-ha-release.yml` failed on every daily run from 2026-11-05 (core `2026.11.0`) to 2026-11-28 (`2026.11.3`) at the post-regeneration `go test`: `TestDeviceBundleSchema` (`hacatalog_test.go:146-158`) reports `device bundle key "components" is optional — want required`. **M:** run logs `42033538809`, `46153344391`; 24 consecutive failures; `gh issue list` shows no issue; hadiff on the 2026.11.3 run said `additive`, `added: null`, `data_changed: true`. **I:** either core 2026.11 really made `components` optional in the device bundle (then the test pins a stale fact and every consumer lags four releases) or the extractor misreads the 2026.11 schema — phase 1 G decides against core at both tags. Second gap: a red scheduled run alerts nobody beyond the Actions e-mail; nothing in the workflow opens an issue or otherwise surfaces a lag. **Fix:** phase 1 G verdict on the fact, then test or extractor; add a failure step (open or update one issue) or a freshness check (`SnapshotVersion` vs latest stable) in CI. |
| CR-P0-gen-02 | low | open | `git describe --tags` runs with `cwd=core` (`script/extract.py:542-555`): for a core tree without its own `.git` inside another repository, the ref is the enclosing repository's describe. **M:** `git describe --tags` from a subdirectory of this worktree prints `v0.4.0-1-g038ac4d`; `.gitignore:2` ignores `core/`, which invites a core export at `./core`. **I:** a regeneration from `HA_CORE=./core` (export) stamps `SnapshotRef = "v0.4.0-…"` — the catalog's own version — and nothing checks the ref against the version. The workflow (a real checkout with tags) is not affected. **Fix:** `git -C core rev-parse --show-toplevel` must equal core, else ref = version; plus the test of the held item below. |
| CR-P0-gen-03 | low | open | **hadiff's "additive" does not imply "every constant unchanged".** `writeType` sorts the values and keeps the first value per identifier (`script/gen/main.go:182-195`), while hadiff compares raw values (`script/hadiff/main.go:140-157`). **M:** `FuzzAdditiveKeepsConstants` — adding `heat-cool` beside `heat_cool` is a minor bump by hadiff, yet `VocabHeatCool` changes its value to `"heat-cool"` and `Valid("heat_cool")` turns false. **I:** improbable with today's snake_case vocabularies (no collision at the pin: `make generate` printed no warning), but the release path auto-merges exactly this class downstream. Same root: the `Platforms` list (`main.go:142-146`) uses `ident` without the dedup, so a platform collision would list one constant twice. **Fix:** make a collision a `gen` error (exit 1) rather than a warning, so the regeneration fails loudly; or have hadiff compare gen's (name → value) pairs. The fuzz target is the guard. |
| CR-P0-gen-04 | note | open | `ident`'s leading-digit guard (`script/gen/main.go:99-103`) is dead: every identifier is prefixed with the type name (`:144`, `:188`, `:203`). It also tests a byte, not a rune (`rune(out[0])`). **M:** read; `FuzzWriteType` 300 s without an invalid identifier. **Fix:** remove, or keep and fix to `utf8.DecodeRuneInString` if `ident` is ever used bare. |
| CR-P0-test-05 | low | open | No fuzz target and no fuzz job: the Makefile has no `fuzz`/`fuzz-smoke` target and `ci.yml` no fuzz step (plan, "Fuzz"). **M:** `grep`. **Fix:** commit `script/gen/fuzz_test.go` with the fix of CR-P0-gen-03, add `make fuzz-smoke` (`go test -run '^$' -fuzz <T> -fuzztime 10000x ./script/gen` per target) and a CI step. |
| CR-P0-test-06 | low | open | Error and decision paths no test reaches (list above): hadiff's `main` — its exit-code and JSON contract read by both release workflows — and the changed-file-set branch `treesDiffer:171-173`; `script/gen` has no test at all (`main`, the collision skip, the `.broken` dump, the missing-vocabulary warning, which lets a vocabulary vanish from `gen_vocab.go` with exit 0); `ReadDir` and `FS` uncovered. **Fix:** a test that builds hadiff and asserts exit codes 0/1/2/3 and the JSON keys; a gen test over a temp data dir (including a missing vocabulary, which should fail, not warn); one-line tests for `ReadDir`/`FS`. |
| (held) CR-P0-gen-07 | — | held | — |
| CR-P0-gen-08 | note | open | The extractor reports and continues on import and introspection errors (`script/extract.py:312`, `:367`, `:405`, `:444`, `:477`, `:531`: `print(..., file=sys.stderr)` and go on) and exits 0. **M:** the local regeneration printed no `  ! ` line; the CI runs of November print a turbojpeg `RuntimeError` traceback from core's camera import that does not stop the extraction. **I:** a skipped table or platform reaches `data/` silently unless a test notices; phase 1 G should list which skip each test guards. **Fix:** count skips and fail on any not on an explicit allow list. |
| CR-P0-sup-09 | note | open | `govulncheck` and a 386 test run are not in CI (`ci.yml`: vet, gofumpt, golangci-lint, codegen check, race tests). With no module dependencies the scan covers the stdlib only, which is still where a toolchain bump matters. **Fix:** optional `govulncheck` step; 386 not needed (no integer-width code). |
| CR-P0-doc-10 | note | open | `make regenerate` stamps with `gofmt` (`script/regenerate.sh:64`), `make generate` with `gofumpt` (`Makefile`, `generate`); today the outputs agree (both runs byte-identical), so this is a latent drift only. **Fix:** use the same formatter in both. |
| CR-P0-doc-11 | note | open | `make setup` installs tools with `go install` (into `$(go env GOPATH)/bin`), but `CLAUDE.md`/`README.md` do not say that directory must be on `PATH`; `make check` then fails at `fmt-check` with `command not found` (measured, first row of the guard table). **Fix:** one line in the docs, or `GOFUMPT ?= $(shell go env GOPATH)/bin/gofumpt` fallback. |

Measured (M) and inferred (I) are kept apart inside each row. One finding
is held in `held/phase-0-evidence-held.md` (not committed, `held/` is in
`.git/info/exclude`).

Not findings: the `make check` run by this agent despite `CLAUDE.md`'s
"no sub-agent runs the full gate" — the coordinator's brief asked for it
as phase-0 evidence; it ran once, sequentially.

# Phase 0 — held findings (go-ha-catalog)

Not to be committed until the pull request that fixes the item merges.
Public report: `notes/review/2026-11-28/phase-0-evidence.md` carries
"(held) CR-P0-gen-07" only.

## CR-P0-gen-07 — low — the snapshot stamp writes the ref into Go source unescaped

- **Where:** `script/regenerate.sh:52-61` (REF from `data/snapshot.json`,
  then `sed "s/…/const SnapshotRef = \"$REF\"/"` into `hacatalog.go`);
  REF is `git describe --tags` of the core checkout
  (`script/extract.py:542-555`); the workflow resolves the ref from
  `releases/latest` or the free dispatch input `tag`
  (`.github/workflows/regenerate-on-ha-release.yml:64-76`, `:90-96`).
- **Claim:** whatever `git describe` prints lands between Go string
  quotes in `hacatalog.go` and in `data/snapshot.json` without escaping;
  the regenerated file is then gofmt'd, tested and auto-merged by the
  pipeline.
- **Measured (M):** `git check-ref-format 'tags/a";var'` accepts a tag
  name containing `"` and `;`; in a scratch copy a REF containing `/`
  makes the `sed` call fail (`Unbekannte Option für »s«`), i.e. a `/` in
  a ref aborts regeneration.
- **Inferred (I):** a tag name containing `"` closes the string literal
  and appends tokens to `hacatalog.go`; git refs cannot contain spaces or
  control characters, so I did not construct a payload that compiles —
  whether one exists is open. The precondition is control of a tag that
  `git describe` reaches in `home-assistant/core` (or an owner dispatch
  pointing at such a ref). Control of core at that point already means
  code execution in the job (the extractor `pip install`s and imports
  core), so this adds no new capability for that attacker; it is a
  second, quieter path into a released file and a robustness defect
  (`/`, `&`, `\` in a ref break or corrupt the stamp). The threat model
  owns the ranking.
- **Proposed fix:** validate VERSION and REF against
  `^[0-9A-Za-z.+-]+$` (CalVer, `git describe` shape) in
  `regenerate.sh` before stamping, failing loudly otherwise; better,
  have `script/gen` (Go, `%q`) write both constants instead of `sed`.
  Guard: a test that `SnapshotRef` and `SnapshotVersion` match that
  pattern and agree with `data/snapshot.json`.
