# Phase 0 — the dispositions

Branch `review/p0`; the pull request is squashed, its single commits stay
retrievable through the pull request's reference. Sources:
`phase-0-evidence.md` (IDs 01–19), `threat-model.md` (IDs 20–49),
`phase-0-verify.md` (verdicts, IDs 50–59), `phase-0-fix-go.md` (the Go side),
`decisions.md` rows 9–16. Severity is the verifier's for every high and medium
and for the sampled lows; the rest is the reviewer's.

The threat model, the verification and the held rows of the evidence and the
Go fix report were held in the review worktree's git-excluded `held/` until
the App and the environments existed (decisions 11, 12); they are published
with this pull request. Rows marked "(held)" were held.

Coordinator commits (the workflows, the extractor and the scripts, which this
repository's `CLAUDE.md` keeps out of agents' hands): `92e3ec5` extractor,
`6106588` extraction and stamping split, `c881441` next version, `5ff162b`
regeneration workflow, `65dccbe` tag and release workflows, `b05a9d9`
Dependabot gate, `72b38c9` CI fuzz/vuln, CodeQL, reproduction, `9553671` docs,
`b573727` CI tool pins.

| ID | sev | disposition | where |
| --- | --- | --- | --- |
| (held) CR-P0-sup-20 | high | fixed `5ff162b`, `6106588` | decision 13 |
| (held) CR-P0-sup-21 | high | fixed `5ff162b`, `65dccbe`; effective with the `release` environment | decisions 11, 10 |
| (held) CR-P0-sup-24 | medium | fixed `5ff162b`, `65dccbe` | decision 13 |
| (held) CR-P0-sup-25 | medium | fixed `b05a9d9` | decision 9 |
| (held) CR-P0-sup-27 | medium | fixed in the settings, applied 2026-11-29 (tag ruleset, immutable releases, `enforce_admins`, SHA pinning); the new required checks follow this merge | decision 10 |
| CR-P0-sup-01 | medium | the silence fixed `5ff162b` (a failing run opens an issue); the cause → phase 1 G | decision 14 |
| CR-P0-sup-29 | — | struck: duplicate of sup-01 | verifier |
| CR-P0-sup-36 | medium | upstream: fixed in go-hamapping, branch `chore/dependabot-gate` | decision 9 |
| CR-P0-gen-20 | medium | fixed `92e3ec5` (the extractor exits non-zero on any vocabulary it cannot read), `42b11ef` (gen fails on a missing vocabulary) | — |
| (held) CR-P0-sup-22 | low (verifier: medium → low) | fixed `5ff162b`, `92e3ec5`: core checked out by commit, `commit` recorded in `snapshot.json` | — |
| (held) CR-P0-sup-23 | low | fixed `5ff162b` | — |
| (held) CR-P0-sup-26 | low | fixed `b05a9d9` | decision 9 |
| (held) CR-P0-sup-28 | low | fixed `5ff162b`, `65dccbe`; effective once the App runs and `RELEASE_PAT` is deleted | decision 12 |
| (held) CR-P0-gen-07 | low | fixed `40bfed0`, `6106588`, `92e3ec5` | — |
| CR-P0-gen-21 | — | struck: duplicate of gen-07 | verifier |
| CR-P0-gen-02 | low | fixed `92e3ec5`: describe and commit only when core is its own repository | — |
| CR-P0-gen-03 | low | fixed `42b11ef`, `29d8c5a`; the fuzz seeds are the regression | `phase-0-fix-go.md` |
| CR-P0-gen-22 | low | fixed `29d8c5a`: removed data facts are breaking | `phase-0-fix-go.md` |
| CR-P0-sup-30 | low | fixed `65dccbe`: same-repository head, App author, generated paths only | — |
| CR-P0-sup-31 | low | fixed `c881441`, `65dccbe`: plain release tags only | — |
| CR-P0-sup-32 | low | fixed `5ff162b`, `65dccbe`, `72b38c9` (no persisted credentials where nothing pushes); SHA pinning → decision 10 | decision 10 |
| CR-P0-sup-33 | low | fixed `72b38c9`: CodeQL for actions and python | — |
| CR-P0-sup-34 | low | fixed `436573d`, `b573727`: one pin in the Makefile, CI uses it | — |
| CR-P0-sup-35 | low | docs `9553671`, `6106588` (run only in a throwaway environment; no paho fallback); a container target → phase 1 S | — |
| CR-P0-test-05 | low | fixed `436573d`, `72b38c9` (CI job `fuzz`) | — |
| CR-P0-test-06 | low | fixed `29d8c5a`, `7b2ea91`, `e5fb178` | — |
| CR-P0-test-20 | low | fixed `72b38c9`: weekly unprivileged `reproduce.yml` | — |
| CR-P0-doc-20 | low | docs `5f79957`, `9553671` | — |
| CR-P0-data-50 | low | → phase 1 G | decision 14 |
| CR-P0-gen-04 | note | fixed `42b11ef` | — |
| CR-P0-gen-08 | note | fixed `92e3ec5` (the turbojpeg traceback is Home Assistant's own logged warning, not a failed vocabulary; it stays) | — |
| CR-P0-sup-09 | note | fixed `72b38c9` (CI job `vuln`) | — |
| CR-P0-doc-10 | note | fixed `436573d`, `6106588` (`script/stamp.sh` formats with gofumpt) | — |
| CR-P0-doc-11 | note | docs `5f79957` | — |

## Guards at `b573727`

`make check` 0, `make generate` without diff, `make fuzz-smoke` 0, `GOARCH=386
go test ./...` 0, govulncheck v1.10.0 no vulnerabilities; `actionlint` v1.7.12
over every workflow 0. Extraction with the new `script/extract.py` and
`EXTRACT_ONLY=1` against a `git archive` export of core `2026.10.4`: `data/`
byte-identical; `script/stamp.sh` over it: `hacatalog.go` and `gen_vocab.go`
identical. The workflows themselves run only on GitHub.

## Settings

Done 2026-11-29 (`phase-0-settings.md`): the App `sukramj-ha-catalog-regen`,
installed on this repository only; variable `REGEN_APP_CLIENT_ID`; secret
`REGEN_APP_PRIVATE_KEY` in the environments `regen` (protected branches) and
`release` (the owner as required reviewer); decision 10's settings in all five
libraries. After this merge: the required checks `fuzz`, `codeql (actions)`,
`codeql (python)`; a dispatched regeneration at `2026.10.4` proves the App
path; then `RELEASE_PAT` is deleted.
