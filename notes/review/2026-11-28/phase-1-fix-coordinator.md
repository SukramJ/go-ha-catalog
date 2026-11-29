# Phase 1 — fixes made in the coordinating session (go-ha-catalog)

2026-11-29. Branch `review/p1` from `91c578b`. `CLAUDE.md` keeps the
workflows, the extractor's rules and `NOTICE.md` in the coordinating session;
these are those rows. The Go, test and doc rows are in `phase-1-fix-go.md`.

| ID | Disposition | Guard |
| --- | --- | --- |
| (held) CR-P1-sup-01 | workflow half `7dddfa1`, `d549769`; settings half with the owner (decision 17) | — |
| (held) CR-P1-sup-02 | `d549769` | — |
| (held) CR-P1-sup-03 | `2aeb52e`; cache deletion with the owner | — |
| CR-P1-sup-20 | `7dddfa1`: `stamp.sh` reads the pin from the Makefile | `TestGofumptHasOnePin` |
| CR-P1-sup-21 | `d549769`, `2aeb52e`: tagging and reproduction open or comment on an issue on failure | — (workflow) |
| CR-P1-sup-22 | `d549769`: `release-on-tag.yml` tests with a read-only token in its own job; the release by `gh release create --verify-tag`, no third-party action | — (workflow) |
| CR-P1-sup-23 | allow-list in all five libraries (decision 19), owner's settings run | — |
| CR-P1-sup-24 | non-provider secret scanning, owner's settings run | — |
| CR-P1-sup-25 | `2aeb52e`: `reviewers` removed from `dependabot.yml` | — |
| CR-P1-sup-26 | fork pull requests of every outside contributor wait for approval, owner's settings run (all five) | — |
| CR-P1-sup-27 | `7dddfa1`: `take-data.sh` checks the snapshot's keys are exactly `commit`, `ref`, `version` and each value | `script/take-data.sh` |
| CR-P1-sup-28 | `4383d66`: `make regenerate-container` (`script/regenerate-container.sh`, `script/Containerfile.regen`); `make regenerate` refuses without `ALLOW_HOST_REGEN=1`. Measured: the unchanged extractor in the container reproduces `data/` at 2026.10.4 byte for byte | — |
| CR-P1-sup-100 | `d549769`: tagging runs on the push to main, so `release` can be restricted to main (owner's settings run) | — |
| CR-P1-gen-20 | `4383d66`: the host venv is keyed by core commit (or version), `pip freeze` digest printed; the container keys its volume by core commit | — |
| CR-P1-doc-20 | `4383d66`: `CLAUDE.md`, `README.md` name `make regenerate-container` | — |
| CR-P1-doc-21 | `7dddfa1`: `script/tables.txt` is the one list (workflow, `take-data.sh`, tests) | `TestReadDirAndFSShowTheSameFiles` |
| CR-P1-data-50 | `bed0156`: infrared discriminator `schema`; the extraction fails if a variant does not require its discriminator | `TestDispatchingPlatforms` |
| CR-P1-data-51 | `bed0156`: "no unit" kept as `""` in `number_device_class_units` and the converters | — (data; docs `e4f71d2`) |
| CR-P1-gen-52 | `bed0156`: `exclusive` / `inclusive` group names on schema keys | `TestExclusiveAndInclusiveGroups` |
| CR-P1-gen-54 | `bed0156`: `_require` on every symbol read; an unparsable `icons.json` and zero `UnitOf*` classes fail | `TestUnitEnumsAreUnitOfClasses`, the schema tables non-empty (`table()`) |
| CR-P1-data-56 | `bed0156`: a one-element list validator yields its whitelist (`supported_color_modes`, vacuum and alarm `supported_features`) | — (data) |
| CR-P1-data-59 | `bed0156`: `entity_platforms`, `device_info_required_one_of` | `TestDeviceBundleSchema` |
| decision 18 | `bed0156`: `bundle_device_info_schema`, `child_device_discovery_schema`, `entity_platforms`, `device_discovery_required_one_of`, `device_info_required_one_of`; each either-or declared and probed against core's validator. Measured: the extraction at 2026.11.3 passes `go test -race .`; hadiff calls it breaking (`components` no longer required, child-device tables, the rule) | `TestDeviceBundleSchema` |
| CR-P1-cite-62 | `7b6eea1`: `extract.py` cites MQTT's rewrite at the pin | — |
| CR-P1-doc-64 | `7b6eea1`: `NOTICE.md` lists all original code | — |
| CR-P1-gen-66 | accepted: recording deprecated enum members (`enums_deprecated`) is a new table for a consumer need nobody has stated; the trap is documented (`8965f04`) and guarded | decision 20 (accepted with a reason) |

Lint found seven style issues in the implementers' code (the gate was not
theirs to run); fixed in one commit.

## The 2026.11.3 catch-up

Not part of this pull request. After the merge, a dispatched regeneration
(`tag` 2026.11.3) opens the regeneration pull request; it auto-merges and its
tag waits for the owner (decision 11). hadiff will call it breaking, so the
tag is `v0.5.0` — the release of decision 3 for this repository, unless
phase 2 adds more first.
