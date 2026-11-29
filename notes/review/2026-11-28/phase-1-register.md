# Phase 1 — register (go-ha-catalog)

Every phase-1 finding of units S and G, the verifier and the pre-merge read,
with its closing status. Details: `phase-1-fix-coordinator.md`,
`phase-1-fix-go.md`; verdicts `phase-1-verify.md`, `phase-1-premerge.md`;
the held rows of unit S in `phase-1-S-held.md` (published with their fix).

| ID | Status |
| --- | --- |
| CR-P1-sup-01 | fixed: workflows `7dddfa1`, `d549769`; settings applied 2026-11-29 (release App 5976071, tag ruleset creation + bypass, REGEN key out of env release) |
| CR-P1-sup-02 | fixed `d549769`, `5c9b70a` |
| CR-P1-sup-03 | fixed `2aeb52e`; caches deleted 2026-11-29 (again after the merge) |
| CR-P1-sup-20 | Makefile part `4fbc582`, `9c7e8e1` (`phase-1-fix-go.md`) |
| CR-P1-sup-21 | `d549769`, `2aeb52e`: tagging and reproduction open or comment on an issue on failure (`phase-1-fix-coordinator.md`) |
| CR-P1-sup-22 | `d549769`: `release-on-tag.yml` tests with a read-only token in its own job; the release by `gh release create --verify-tag`, no third-party action (`phase-1-fix-coordinator.md`) |
| CR-P1-sup-23 | fixed: allow-list in all five libraries (decision 19), applied 2026-11-29 |
| CR-P1-sup-24 | accepted: the PATCH is accepted but non-provider patterns stay disabled — not available for this account; push protection and provider patterns are on |
| CR-P1-sup-25 | `2aeb52e`: `reviewers` removed from `dependabot.yml` (`phase-1-fix-coordinator.md`) |
| CR-P1-sup-26 | fixed: fork pull requests of all outside contributors wait for approval (all five), applied 2026-11-29 |
| CR-P1-sup-27 | `7dddfa1`: `take-data.sh` checks the snapshot's keys are exactly `commit`, `ref`, `version` and each value (`phase-1-fix-coordinator.md`) |
| CR-P1-sup-28 | `4383d66`: `make regenerate-container` (`script/regenerate-container.sh`, `script/Dockerfile.regen`); `make regenerate` refuses without `ALLOW_HOST_RE (`phase-1-fix-coordinator.md`) |
| CR-P1-gen-20 | `4383d66`: the host venv is keyed by core commit (or version), `pip freeze` digest printed; the container keys its volume by core commit (`phase-1-fix-coordinator.md`) |
| CR-P1-doc-20 | docs `8965f04` (`phase-1-fix-go.md`) |
| CR-P1-doc-21 | test `c78e81b`, docs `8965f04` (`phase-1-fix-go.md`) |
| CR-P1-data-50 | `ca05c9f` (`phase-1-fix-go.md`) |
| CR-P1-data-51 | `e4f71d2` (`phase-1-fix-go.md`) |
| CR-P1-gen-52 | `0b5e77e` (`phase-1-fix-go.md`) |
| CR-P1-conc-53 | fixed `0d014ff` (break) (`phase-1-fix-go.md`) |
| CR-P1-gen-54 | `bed0156`: `_require` on every symbol read; an unparsable `icons.json` and zero `UnitOf*` classes fail (`phase-1-fix-coordinator.md`) |
| CR-P1-gen-55 | fixed `9bc0fc4` (`phase-1-fix-go.md`) |
| CR-P1-data-56 | `f4f3984` (`phase-1-fix-go.md`) |
| CR-P1-api-57 | fixed `3ceed38` (`phase-1-fix-go.md`) |
| CR-P1-api-58 | docs `8965f04` (`phase-1-fix-go.md`) |
| CR-P1-data-59 | `bed0156`: `entity_platforms`, `device_info_required_one_of` (`phase-1-fix-coordinator.md`) |
| CR-P1-doc-60 | docs `8965f04` (`phase-1-fix-go.md`) |
| CR-P1-doc-61 | docs `8965f04` (`phase-1-fix-go.md`) |
| CR-P1-cite-62 | Go half `8965f04` (`phase-1-fix-go.md`) |
| CR-P1-doc-63 | docs `da33a6c` (`phase-1-fix-go.md`) |
| CR-P1-doc-64 | docs `8965f04` (`phase-1-fix-go.md`) |
| CR-P1-doc-65 | docs `8965f04` (`phase-1-fix-go.md`) |
| CR-P1-gen-66 | Go/test part `a0d58de`, docs `8965f04` (`phase-1-fix-go.md`) |
| CR-P1-gen-67 | fixed `6d2f73a` (coordinator's add-on) (`phase-1-fix-go.md`) |
| CR-P1-gen-68 | fixed `ac70c70` (break) (`phase-1-fix-go.md`) |
| CR-P1-test-69 | fixed `95b65a1` (`phase-1-fix-go.md`) |
| CR-P1-test-70 | fixed `5502df9` (`phase-1-fix-go.md`) |
| CR-P1-sup-150 | fixed `5c9b70a` |
| CR-P1-sup-152 | fixed `5c9b70a` (documented) |
| CR-P1-sup-153 | fixed `5c9b70a` |
| CR-P1-test-154 | fixed `5c9b70a` (TestNoUnitIsAUnit, TestListWhitelistsAreExtracted) |
| CR-P1-api-155 | consumer lift wave: load once per process at the four call sites |
| CR-P1-sup-151 | fixed `5c9b70a` |
| CR-P1-sup-156 | fixed `5c9b70a` |
| CR-P1-sup-157 | fixed `5c9b70a` (script/Dockerfile.regen); check Dependabot's log after the merge |
| CR-P1-sup-100 | fixed `d549769`; env release restricted to main, applied 2026-11-29 |

Open after the merge: the 2026.11.3 catch-up by dispatch (its tag waits; not
approved before phase 2 converges, decision 3); the caches once more; api-155 in
the consumer lift wave.
