# Phase 2 (run 1) — Go/doc fixes

Branch `review/p2`, base 347b877. Targeted runs only:
`GOMAXPROCS=2 go test -race -p 2 ./script/hadiff/` and `.`, `go vet ./script/hadiff/`,
gofumpt v0.11.0 on the touched Go files.

| Row | Commit | Test / check |
| --- | --- | --- |
| CR-P2-gen-11 | 818ca0f fix(hadiff): an empty group list and a formerly empty object tighten nothing | `TestEmptyGroupListIsNoConstraint`, `TestRequiredKeyInAFormerlyEmptyObjectIsAdditive` (red before: `device_discovery_required_one_of added []`, `child_device_discovery_schema.components added as required`) |
| CR-P2-gen-12 | 078ec47 fix(hadiff): a vanished constraint is additive, as the package doc says | `TestVanishedConstraintIsAdditive` (red before: `keys.mode.allowed removed`, `keys.step.type removed`, group list removed/emptied); package doc rewritten to one rule: removing a constraint is additive, adding or tightening one breaking |
| CR-P2-doc-15 | e393e58 test: point the staleness messages at make generate | `go test .`; `make generate` (per row and verify), not `make regenerate-container`: both failures are gen_vocab.go lagging committed data/ |
| CR-P2-doc-13 | af219fe docs(changelog): list the data changes consumers see | `git diff 91c578b..347b877 -- data/` re-read; `""` unit, groups, whitelists (paths from data/mqtt.json), hadiff rule |
| CR-P2-doc-14 | 178eda3 docs: one wording for the bump rule in README and CLAUDE.md | README and CLAUDE.md share the wording; `script/next-version.sh:7-9`, `:17` and `release-on-tag.yml:6-7` left to the coordinator |
| CR-P2-doc-16 | 1614530 docs(claude): which waiting tag run to approve, and the expected failure issue | matches `tag-on-regen-merge.yml:175-178`, `:248`, `:260` |

Scope note: gen-12 also treats a vanished `type` on a schema key as additive
(same class as `allowed`); a vanished `discriminator` stays breaking.
