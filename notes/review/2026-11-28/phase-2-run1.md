# Phase 2 run 1 — full cut (go-ha-catalog)

- **Code:** HEAD `347b877` (branch `review/p2` = origin/main after phase 1,
  #32); worktree clean before and after (untracked `regen-work/` and `held/`
  only).
- **Date:** 2026-11-29. Full-cut reader (Opus), read-only.
- **Scope:** every tracked file except `data/*.json` (each table sampled once
  against core `2026.10.4`, `git archive` export) and `notes/` (read: plan,
  decisions 1–20, phase-1 register, S, G heads, pre-merge, threat model
  headings, held phase-1 S). Weight: the delta `91c578b..347b877` (45 files,
  +2991/−464) read line by line; every phase-1 row marked fixed re-checked;
  the rest adversarially. Repository settings by `gh api` GETs only.
- **Run:** `GOMAXPROCS=2 go test -p 2 -count=1 . ./script/...` → 4 × ok.
  Catch-up dry run in a `git archive HEAD` copy (scratchpad):
  `take-data.sh regen-work/x-11.3 2026.11.3 92da9f1…` → `stamp.sh` → the same
  tests → 4 × ok; `gen_vocab.go` unchanged except the header, `hacatalog.go`
  only the two stamp lines. hadiff `data` → `x-11.3`: breaking (1 removed:
  `components.required` true → false; 3 tightened). hadiff `v0.4.0` → `data`:
  breaking, 84 tightened facts (phase-1 data fixes). Data samples: Stage-0
  `device_classes.json`, `sensor.json` byte-equal to core's (jq -S); icons
  `climate` equal; `sensor_device_class` = core's `SensorDeviceClass` members
  (62); `ClimateEntityFeature`, `UnitOfPower`, `DEVICE_CLASS_STATE_CLASSES
  [energy]`, abbreviation counts (275 + 14) match.
- **Not run:** `make check`, repo-wide lint (CLAUDE.md); no container run, so
  `make regenerate-container` was read, not executed; podman is not installed
  here (sup-04 is inferred). actionlint/zizmor not installed.
- **Settings measured:** ruleset 28322317 (tag `refs/tags/v*`: `update`,
  `deletion`, `non_fast_forward`, `creation`; bypass admin role 5 and
  Integration 5976071, both `always`); env `release`: reviewer SukramJ,
  custom branch policy `main`, secret `RELEASE_APP_PRIVATE_KEY` only; env
  `regen`: `protected_branches`, secret `REGEN_APP_PRIVATE_KEY` only; repo
  variables `REGEN_APP_CLIENT_ID`, `RELEASE_APP_CLIENT_ID`, no repo secret;
  `allowed_actions: selected` (GitHub-owned + `dependabot/fetch-metadata@*`),
  `sha_pinning_required`; fork approval `all_external_contributors`; default
  token read, cannot approve PRs; immutable releases on; caches 0; `main`: 8
  checks pinned to app 15368, strict, 0 approvals, `enforce_admins`; squash
  only, auto-merge on. Dependabot's `docker` job on `/script` read
  `Dockerfile.regen` (log: "Checking if python 3.14-slim needs updating").

Severity, then status (all open), `file:line`, claim with **M:** measured and
**I:** inferred apart, reference, proposed fix.

| ID | sev | status | finding |
| --- | --- | --- | --- |
| (held) CR-P2-sup-01 | medium | open | held |
| (held) CR-P2-sup-02 | low | open | held |
| CR-P2-sup-03 | low | open | **`release-on-tag.yml` is the one pipeline workflow without a failure report.** **Where:** `release-on-tag.yml:26-45` (`verify`: `go test ./...` on the tagged tree), `:47-92` (`create_release`); no `report-failure` job. **M:** the file; `regenerate-on-ha-release.yml:400-422`, `tag-on-regen-merge.yml:235-256`, `reproduce.yml:211-232` each have one (CR-P1-sup-21's fix covered tag and reproduce only). **I:** the tag is pushed by the release App, so a red `verify` (or a `gh release create` refused) notifies nobody; the `v*` tag stays without a GitHub release while the Go proxy already serves it, and — with immutable releases locking only published releases — unprotected against the bypass actors (held sup-02). **Fix:** the same `report-failure` job (`needs: [verify, create_release]`, `if: failure() && github.repository_owner == 'SukramJ'`, `issues: write`, title "Release creation failing"). |
| CR-P2-sup-04 | low | open | **`make regenerate-container` fails under rootless podman, the engine it prefers.** **Where:** `script/regenerate-container.sh:19` (`podman` before `docker`), `:54` (`--user "$(id -u):$(id -g)"`), `:69`, `:75-78` (bind mounts of `$CORE` and `$OUT`, created by the host user). **M:** the lines; podman not installed on this host, the script was not run. **I:** rootless podman maps the host user to container root; `--user 1000:1000` inside is a sub-UID that owns neither mount, so the extractor cannot write `/out` (mode 755, owned by "root" inside) and `git` refuses `/core` as dubious ownership (`extract.py:743-753` swallows that → no `commit` → `take-data.sh:33` fails). Loud, local only; README.md:91-92 promises "podman or docker". **Fix:** for podman add `--userns=keep-id` to `HARDEN` (and to the `chown` run, or skip it), or prefer docker and say so; one line in README. |
| CR-P2-sup-05 | low | open | **No monotonic check: an older stable tag regenerates a downgrade that auto-merges.** **Where:** `regenerate-on-ha-release.yml:82-116` (only `TAG = CURRENT` skips). **M:** the lines. **I:** a dispatch with an older `tag` (e.g. to re-check a release — `reproduce.yml` is the tool for that) or a `releases/latest` that names a backport passes every check, gets a "breaking" PR that auto-merges main back to the old data (path allow-list and CI pass); the tag still waits for approval and the next daily poll restores the latest, but `main` carries the downgrade for up to a day and its merge enters the next release's diff. **Fix:** in `resolve`, refuse (or require `force`) when `sort -V` puts `TAG` before `CURRENT`. |
| CR-P2-sup-06 | note | open | **A rejected or expired release approval opens a "Release tagging failing" issue.** **Where:** `tag-on-regen-merge.yml:235-237` (`if: failure()`), `:154-159` (tag job in `release`). **M:** the lines. **I (U, GitHub semantics):** a reviewer's rejection, and a 30-day expiry, end the job as failed; decision 3 has the owner reject or leave every catalog tag until phase 2 converges, so each regeneration in that period files noise on the issue that should signal a broken pipeline. **Fix:** skip the report when the tag job's result is a rejection (`needs.tag.result == 'failure'` cannot tell — compare `github.run_attempt`'s pending-deployment state via `gh api …/runs/$RUN/approvals`), or document that a rejection comments on the issue. |
| CR-P2-sup-07 | note | open | **The jobs that run Home Assistant's code set up Go they do not use.** **Where:** `regenerate-on-ha-release.yml:134-139` (`extract`), `reproduce.yml:178-182`. **M:** both run `regenerate.sh` with `EXTRACT_ONLY=1`, which exits before `stamp.sh` (`script/regenerate.sh:69-70`); `extract.py` calls only `git`. **I:** a toolchain download beside untrusted code is surface without purpose. **Fix:** drop both steps. |
| CR-P2-sup-08 | note | open | **`build` takes the release identity from the job that ran untrusted code.** **Where:** `regenerate-on-ha-release.yml:61-63` (job outputs of `extract`), `:209-210` (`take-data.sh` checks `snapshot.json` against them). **M:** the lines. **I:** the `resolve` step runs before Home Assistant's code, so its outputs are honest unless that code tampers with the runner; but then it writes both the snapshot and could misreport the tag. `build` holds a read token and could re-resolve `TAG` → commit itself (same `gh api` calls) and compare. Defence in depth only; the data's integrity already rests on the extraction. **Fix:** re-resolve in `build` and fail on a mismatch with `needs.extract.outputs`. |
| CR-P2-sup-09 | note | open | **`vuln` (govulncheck) is not a required check.** **Where:** `ci.yml:102-115`; `main` protection lists `lint`, `test` ×3, `fuzz`, `codeql` ×3. **M:** `gh api …/branches/main/protection`. **I:** a regeneration PR auto-merges while govulncheck is red (stdlib advisories against the pinned Go); with no module dependencies the exposure is the toolchain only. **Fix (owner):** add `vuln` (app 15368) to the required checks, or note why not. |
| CR-P2-gen-10 | low | open | **The bundle's one-of probe yields `[]` silently when core renames its validator.** **Where:** `script/extract.py:622-630` (`optional=True`), `:707-711`. **M:** the lines; at 2026.11.3 the function is `validate_device_discovery_components` (`2026.11.3:components/mqtt/schemas.py:319-328`), called from `discovery.py:365`, not from the schema. **I:** a rename upstream with `components` still Optional produces `device_discovery_required_one_of: []` and no failure; hadiff then calls it breaking (a changed `*required_one_of`) and the owner sees it at approval, but the extraction itself has lost the rule silently — the class CR-P0-gen-20/CR-P1-gen-54 closed elsewhere. `TestDeviceBundleSchema` would catch it only through `components` not being Required. **Fix:** with the function missing, fail unless some member of `group` is Required in the bundle schema (the docstring's own premise, "the schema's Required carries the fact"). |
| CR-P2-gen-11 | note | open | **hadiff over-reports two "tightenings" that tighten nothing.** **Where:** `script/hadiff/main.go:315-327` (`added`), `:369-373`. **M:** `hadiff -old <v0.4.0 data> -new data` lists `device_discovery_required_one_of added []`; `data` → `x-11.3` lists `child_device_discovery_schema.components added as required` and `.identifiers added as required`, though `child_devices` itself is new and optional. **I:** the verdict is right in both cases (other facts make it breaking), but a release whose only change is a new optional sub-object with required members, or an empty group list, is called breaking. **Fix:** an empty group list is not a tightening; a required key added to an object that was empty before is additive. Test each. |
| CR-P2-gen-12 | note | open | **hadiff treats a vanished whitelist as breaking and a vanished group as additive.** **Where:** `script/hadiff/main.go:351-356`, package doc `:26-28` ("a wider whitelist … is additive"). **M:** an `allowed` key removed from a schema key lands in `removed_data`; `exclusive`/`inclusive` removal is skipped as loosening. **I:** dropping `allowed` is the widest loosening; conservative, but the doc's rule says otherwise. **Fix:** treat `allowed` like the groups (vanishing = additive), or say in the doc why not. |
| CR-P2-doc-13 | low | open | **CHANGELOG "Unreleased" omits the data changes consumers will see.** **Where:** `CHANGELOG.md:12-74`. **M:** `git diff 91c578b..347b877 -- data/`: `number_device_class_units` aqi/ph `[]` → `[""]`, power_factor gains `""`, `converters.unitless` gains `""`; `allowed` on light json `supported_color_modes`, vacuum and alarm `supported_features`; `exclusive`/`inclusive` on 30+ platforms; none is listed (only the Go-side `Exclusive`/`Inclusive` fields and the infrared discriminator). **I:** `""` as a member of a unit list is a semantic change for a consumer iterating units (go-hamqtt, go-hamapping); `aqi: []` changed meaning from "nothing listed" to "unitless only". hadiff calls the release breaking for them, so the release note should say why. **Fix:** a "Changed (breaking)" line: "no unit" now appears as `""` in `NumberDeviceClassUnits` and `Converters` (migration: treat `""` as "no unit"); a "Fixed" line for the list whitelists. |
| CR-P2-doc-14 | note | open | **Stale wording on the bump rule and the tag path.** **Where:** `script/next-version.sh:7-9`, `:17` ("major" = a constant disappeared / "a removal"); `README.md:68-72` (breaking = removed constant or data fact; tightened constraints missing, CLAUDE.md:115-119 has them); `release-on-tag.yml:6-7` ("the unattended regeneration workflow pushes its tags" — `tag-on-regen-merge.yml` does). **M:** the lines. **Fix:** one wording across the three, taken from `CLAUDE.md:113-119`. |
| CR-P2-doc-15 | note | open | **Two test messages send the reader to `make regenerate`, which now refuses.** **Where:** `hacatalog_test.go:449`, `:485`. **M:** `Makefile:103-107` refuses without `ALLOW_HOST_REGEN=1`; both failures (stale generated platforms / an enum value not generated) are fixed by `make generate`. **Fix:** name `make generate`. |
| CR-P2-doc-16 | note | open | **CR-P1-sup-152's documentation half is in the workflow only.** **Where:** `tag-on-regen-merge.yml:162-167` (comment present); `CLAUDE.md:159-170` (no word on "re-run all jobs" or "reject the older run first"). **M:** `grep -i re-run CLAUDE.md` → nothing relevant. **Ref:** pre-merge row sup-152 fix ("One comment line in the workflow and `CLAUDE.md`"). **Fix:** one sentence in "Versioning and release". |

Other, not a finding: issue #29 "Regeneration failing" (a 2026.10.4 run before
#30) is still open; the next failure of any regeneration comments there. Close
it when the owner has read it.

## Phase-1 rows re-checked

| ID | Verdict |
| --- | --- |
| CR-P1-sup-01 | holds for its scope (two Apps, keys per environment, `creation` restricted, push job git/gh only, `persist-credentials: false`, token by `extraheader`); residuals: held CR-P2-sup-01 (what the approval shows; `hacatalog.go` admitted whole), held CR-P2-sup-02 (bypass covers update/deletion) |
| CR-P1-sup-02 | holds (`tag-on-regen-merge.yml:116-123` base = last release, contains-check; `:208` stale-base check; job-level concurrency `:168-170`) |
| CR-P1-sup-03 | holds (`cache: false` in every `setup-go`; `gh api …/actions/caches` → 0) |
| CR-P1-sup-20 | holds (`stamp.sh:57-60` reads the Makefile; `TestGofumptHasOnePin`) |
| CR-P1-sup-21 | holds for tag and reproduce; `release-on-tag.yml` uncovered → CR-P2-sup-03 |
| CR-P1-sup-22 | holds (`verify` read-only; `gh release create --verify-tag`) |
| CR-P1-sup-23 | holds (selected: GitHub-owned + `dependabot/fetch-metadata@*`) |
| CR-P1-sup-24 | accepted, holds (non-provider patterns still disabled) |
| CR-P1-sup-25 | holds (no `reviewers` in `dependabot.yml`) |
| CR-P1-sup-26 | holds (`all_external_contributors`) |
| CR-P1-sup-27 | holds (`take-data.sh:32-36`) |
| CR-P1-sup-28 | holds for docker; incomplete for rootless podman → CR-P2-sup-04 |
| CR-P1-gen-20 | holds (`regenerate.sh:118-128` venv per commit/version; container volume per commit `regenerate-container.sh:53`) |
| CR-P1-doc-20 | holds (`CLAUDE.md:12`, `:225`, README.md:91-106) |
| CR-P1-doc-21 | holds (`script/tables.txt` in `take-data.sh`, push job `:310-311`, `:336-337`, classify `:105-106`, `tableNames` in the tests) |
| CR-P1-data-50 | holds (infrared `schema`, both variants require it; `TestDispatchingPlatforms`) |
| CR-P1-data-51 | holds, guarded (`TestNoUnitIsAUnit`); CHANGELOG gap → CR-P2-doc-13 |
| CR-P1-gen-52 | holds (`GROUP_MARKERS`, `_fail` on a missing group; `TestExclusiveAndInclusiveGroups`, citations re-read at 2026.10.4) |
| CR-P1-conc-53 | holds (deep copies; `TestLoadResultsShareNothing`, `TestMutatingAResultDoesNotReachTheNextCall`; `Platforms()` a func) |
| CR-P1-gen-54 | holds (`_require` throughout, icons/units fail); residual in the optional probe → CR-P2-gen-10 |
| CR-P1-gen-55 | holds (hadiff `changed_data`, tests `TestKeyAddedAsRequiredIsBreaking`, `TestNewConstraintIsBreaking`, `TestConstraintGroupsAreBreaking`); over-reporting → CR-P2-gen-11 |
| CR-P1-data-56 | holds, guarded (`TestListWhitelistsAreExtracted`; citations re-read) |
| CR-P1-api-57 | holds (`Icon.StateAttributes`, cloned) |
| CR-P1-api-58 | holds (doc `hacatalog.go:81-87`; `qos` allowed only on light json, M) |
| CR-P1-data-59 | holds (`entity_platforms` 30 entries, `device_info_required_one_of` probed; 2026.11.3 citations `schemas.py:193-211`, `:282-287` re-read) |
| CR-P1-doc-60, -61, -63, -64, -65 | hold (CHANGELOG exists; µ wording and citations `sensor.py:141-143`, `:148-155` re-read; `hunt.md` `model: opus`; `TestSnapshotConstantsMatchTheData` names `stamp.sh`) |
| CR-P1-cite-62 | holds (no `_native_unit_of_measurement_compat` left outside notes) |
| CR-P1-gen-66 | holds (CLAUDE.md:67-77 states the dead `_DEPRECATED_` test and the prefix guard) |
| CR-P1-gen-67 | holds (one strict pattern pair in `gen/main.go`, `extract.py:738-740`, `stamp.sh:69-76`) |
| CR-P1-gen-68 | holds (`pm4` initialism; CHANGELOG migration) |
| CR-P1-test-69 | holds (`TestUnknownVocabularyFails`) |
| CR-P1-test-70 | holds (`TestEveryPlatformHasASchema` exempts `device_automation`, `tag`) |
| CR-P1-sup-150 | holds (`build` records `base`, `push` checks it out, `:183-188`, `:283-289`) |
| CR-P1-sup-151 | holds (`regenerate-container.sh:83-86`: check first, `cp -P`) |
| CR-P1-sup-152 | incomplete: workflow comment only → CR-P2-doc-16 |
| CR-P1-sup-153 | holds (`tag-on-regen-merge.yml:68-73`) |
| CR-P1-sup-156 | holds (both subjects "breaking catalog changes") |
| CR-P1-sup-157 | holds (Dependabot's docker job reads `Dockerfile.regen`, M log) |
| CR-P1-sup-100 | holds (env `release` custom branch policy `main`; trigger `push` to main) |
| CR-P1-test-154 | holds (the two tests above) |
| CR-P1-api-155 | open by design (consumer lift wave), not re-checked |

No row regressed.

## File coverage

Read in full: `.github/workflows/` all 7 — `regenerate-on-ha-release.yml`
(422), `tag-on-regen-merge.yml` (256), `release-on-tag.yml` (92),
`reproduce.yml` (117), `ci.yml` (115), `codeql.yml` (58),
`dependabot-auto-merge.yml` (46); `.github/dependabot.yml` (52);
`script/extract.py` (829); `script/take-data.sh` (40); `script/stamp.sh` (48);
`script/regenerate.sh` (73); `script/regenerate-container.sh` (92);
`script/Dockerfile.regen` (12); `script/next-version.sh` (57);
`script/tables.txt` (9); `script/hadiff/main.go` (471);
`script/internal/vocab/vocab.go` (148); `hacatalog.go` (460);
`copies_test.go` (122); `pins_test.go` (71); `Makefile` (131); `CLAUDE.md`
(387); `CHANGELOG.md` (74); `go.mod` (3); `.claude/settings.json` (3);
`.gitignore` (6).

Read in part (the delta plus the parts named): `hacatalog_test.go` (668:
`:1-60`, `:112-360`, `:440-487`, `:556-668`); `script/gen/main.go` (224:
delta, `:40-80`, the emit lines); `README.md` (124: `:13-124`); `NOTICE.md`
(57: delta, the table header); `.claude/agents/hunt.md` (60: delta, model
lines of all four); `.golangci.yaml` (111: `:1-40`).

Checked by run or listing, not read line by line: `script/hadiff/main_test.go`
(396), `script/gen/main_test.go` (168), `script/gen/fuzz_test.go` (204),
`script/internal/vocab/vocab_test.go` (86) — test names, all green;
`gen_vocab.go` (1207, generated: delta `Platforms` and `PM4`, regenerated
equal from `x-11.3` but for the header); `.claude/agents/guard.md` (75),
`impl.md` (66), `sweep.md` (47) — model and gate lines; `LICENSE` (21);
`script/gen/testdata/fuzz/FuzzAdditiveKeepsConstants/47ee99290b424e3a` (3),
`…/realistic-heat-cool` (3).

`data/*.json` (9 files, 11 009 lines): each table sampled once against core
2026.10.4 (see the header); the delta to `regen-work/x-11.3` read in full for
`mqtt.json`, `device_classes.json`.
