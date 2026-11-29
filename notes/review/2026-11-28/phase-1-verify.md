# Phase 1 — verification (go-ha-catalog, held)

Held: covers the held rows of `held/phase-1-S-held.md`. Untracked (`held/` in
`.git/info/exclude`). Written 2026-11-29 by the single phase-1 verifier
(Opus), read-only: no tracked file changed, no setting changed, nothing
committed; `gh` GETs only. `make check` and repo-wide lint **not** run
(`CLAUDE.md`). Core read only from the `git archive` exports
`…/scratchpad/core-2026.10.4` and `…/scratchpad/core-2026.11.3`.

- **HEAD:** `review/p1` at `91c578b` (= origin/main after phase 0).
- **Inputs:** `notes/review/2026-11-28/phase-1-S.md`, `held/phase-1-S-held.md`,
  `notes/review/2026-11-28/phase-1-G.md`; context `README.md`, `decisions.md`
  (1–16), `phase-0-register.md`, `held/phase-0-verify.md`.
- **Marks:** **M** measured (line read at HEAD or at the core tag, command or
  `gh api` GET run 2026-11-29), **I** inferred, **U** unverified GitHub/
  library behaviour stated from documentation knowledge, not re-read today.
- **Scope:** every high and medium (S: sup-01, sup-02; G: data-50, data-51,
  gen-52); lows/notes sampled — S: sup-03 (held), sup-20, sup-22, sup-25,
  sup-27, doc-20, doc-21 (7 of 13); G: conc-53, doc-61, gen-68, test-70 (4 of
  18); the decision-14 design; duplicates against phase 0 and across S/G.

## Unit S — verdicts

| ID | Unit sev → verified | Verdict | Evidence | Fix comment |
| --- | --- | --- | --- | --- |
| CR-P1-sup-01 (held) | medium → **medium** | confirmed; residual of CR-P0-sup-27 (not a duplicate) | **M** `gh api …/rulesets/28322317`: target tag, `refs/tags/v*`, rules `update`,`deletion`,`non_fast_forward`, `bypass_actors: []` — no `creation`. **M** environments: `regen` (`protected_branches: true`, no reviewer) and `release` (reviewer SukramJ, `deployment_branch_policy: null`) both list `REGEN_APP_PRIVATE_KEY`; repo secrets 0. **M** `main` protection: 0 approvals, 8 checks app 15368, strict, `enforce_admins`. **M** `regenerate-on-ha-release.yml:173-187` (token minted, then `actions/checkout` with it, no `persist-credentials: false` — every other checkout in the repo sets it), `:225` `script/stamp.sh` → `stamp.sh:17` `go run mvdan.cc/gofumpt@v0.11.0`, `:233`, `:247` build/test after the token is on disk. **I** who: anyone with code execution in the unattended `publish` job (a compromised pinned action, the Go toolchain download, a module fetch) or the key itself; with it, `git tag v0.x && git push` on any commit (even an unmerged branch) — the Go proxy serves it to ten consumers with no owner approval; decision 11's gate binds only the workflow. `dependabot-auto-merge.yml`/`release-on-tag.yml` `contents: write` tokens can likewise create (not move) a `v*` tag. Phase-0 verify already noted "creation is not restricted" (sup-27) as an inference that no row carried. Low likelihood (no third-party code in `publish`), release-to-consumers impact → medium holds. **U:** secrets referenced by a job reach the runner at job start and sit in the worker's memory (the tj-actions memory-dump technique) — standard, not re-read. | Right, but (a)+(b) only work together: a `creation` rule whose bypass is the same App whose key sits in the unattended `regen` env changes nothing. Minimal effective set: **(b)** `creation` rule with bypass = owner role + a **release-only App** (contents write) and **(a)** that App's key only in `release`; the regen App then cannot create tags at all. (c) `persist-credentials: false` on the publish checkout and pushing via `git -c http.extraheader` / `gh` in the last step only is a one-line reduction worth taking now; the full build/push split is optional. (d) CODEOWNERS: owner decision, not needed for the gate. Guard: a weekly read-only `gh api` check of the ruleset (rules ⊇ creation, bypass exact) — note it needs a token that can read rulesets (`administration: read`); the default `GITHUB_TOKEN` cannot, so it needs the App or stays a manual phase-2 check. |
| CR-P1-sup-02 (held) | medium → **medium** | confirmed | **M** `tag-on-regen-merge.yml:30-33` (every `pull_request: closed` on main), `:38-40` (workflow-level `concurrency: tag-regen`, `cancel-in-progress: false`), `:100-101` (hadiff `SHA^` → `SHA`), `:127-132` (`tag` in env `release`). **M** runs list: skipped runs of non-regen PRs (#31 46237586645, review/p0 46231639526, …) are runs of this workflow, so they enter the group. **U (GitHub docs, concurrency):** a run waiting for an environment approval is in progress and holds the group; of the runs queued behind it only the newest stays pending, an earlier pending one is cancelled. **I** who: nobody hostile — the daily regeneration plus any other PR closing while an approval is open (approval may wait up to 30 days) loses the earlier regen's classification; a rejected approval leaves its data on main untagged. Effect: the next tag's report and bump cover only its own merge, so a removal (hadiff major → minor bump) can ship as a patch bump in a release whose report the owner never saw — the gate's information is wrong, not just late. | Right and close to minimal. Minimal set: (1) diff base = last plain release tag (same filter as `next-version.sh`), not `SHA^`; (2) move `concurrency` from workflow to the `tag` job (skipped non-regen runs then never touch the group; a pending tag job replaced by a newer one is harmless once (1) holds, because the newer diff covers the older merge); (3) the "refuse if a `v*` tag already points at this commit or a descendant" check — cheap, keep. Also: `report-failure` (sup-21) must fire on `cancelled()` in this workflow, else a replaced run is still silent. Guard as proposed (hadiff A→B removes, B→C adds ⇒ A→C major). |
| CR-P1-sup-03 (held) | low → **low** | confirmed; residual of CR-P0-sup-24 beyond decision 13's scope | **M** `ci.yml:37`, `:81`, `:98`, `:112`, `codeql.yml:49` `cache: true`; `gh api …/actions/caches`: `setup-go-*` Linux/macOS/Windows on `refs/heads/main` (2026-11-26) and `codeql-overlay-base-database-*` (2026-11-23). **M** extract/reproduce `cache: false` (`regenerate-on-ha-release.yml:135`, `reproduce.yml:67`). **I/U** a process in `extract` (runs on `main`, executes core + PyPI) can lift the runner's cache token from the worker (Cacheract) and write main-scoped entries that PR runs of `ci.yml` restore. Effect bounded: false-green required checks for a regen PR whose paths are already limited; release still owner-gated. Low stands. | Right; `cache: false` in `ci.yml`/`codeql.yml` is the minimal fix (no module deps — measured `go.mod` has no `require`), then the owner deletes existing caches. |
| CR-P1-sup-20 | low → **low** | confirmed; residual of CR-P0-sup-34 (reintroduced by `stamp.sh`) | **M** `script/stamp.sh:17`, `Makefile:24`, `:98`, `:22-23`; `ci.yml:41-61` uses `make setup` + bare `gofumpt`. | Fix is larger than needed. Minimal: `stamp.sh` derives the default from the Makefile (`GOFUMPT_VERSION` read with `sed` from `$ROOT/Makefile`) or the publish job calls `make stamp` with `GOFUMPT="go run mvdan.cc/gofumpt@$(GOFUMPT_VERSION)"`; one source either way. `Makefile:98`'s second format is harmless; the grep guard is fine. |
| CR-P1-sup-22 | low → **low** | confirmed | **M** `release-on-tag.yml:15-16` workflow `contents: write`, `:44-45` `go test ./...`, `:72-82` softprops `# v3`. Overlaps sup-01 (the write token can create tags) but its fix is independent. | Right. `gh release create --verify-tag --notes-file … --generate-notes` is valid (notes file prepended). With immutable releases on, keep `--draft=false` default. |
| CR-P1-sup-25 | note → **note** | confirmed (U) | **M** `dependabot.yml:12-13`, `:33-34`. **U** GitHub's 2025 announcement retiring `reviewers` in favour of CODEOWNERS. Same row as MB-P1-sup-55 in go-modbus (one family sweep). | Right. |
| CR-P1-sup-27 | note → **note** | confirmed | **M** `regenerate-on-ha-release.yml:215-222` checks `.version`, `.commit` only; `stamp.sh:21-33` pattern-checks `ref`; `extract.py:579-601` writes `commit` only when core is its own repo (always in CI). | Right; `keys == ["commit","ref","version"]` holds in CI only — keep it in the workflow, not in `stamp.sh` (local runs may lack `commit`). |
| CR-P1-doc-20 | low → **low** | confirmed | **M** `CLAUDE.md:191` (Sonnet row runs `make regenerate HA_CORE=../core`) vs `:162-164`; `:12`. Not a duplicate of G's doc-65 (other row of the same table). | Right; one edit with doc-65. |
| CR-P1-doc-21 | note → **note** | confirmed | **M** `regenerate-on-ha-release.yml:201-202`, `:209`; `hacatalog_test.go:51` (exactly 9); `extract.py:627-637` nine fixed names; `data/` 9 files. | Right; one shared name list (also used by `take-data.sh` of sup-28's design). |

**S, new:**

| ID | sev | Finding |
| --- | --- | --- |
| CR-P1-sup-100 | note | **The `release` environment cannot get a branch policy while its job runs on `pull_request`.** **M** `release`: `deployment_branch_policy: null`; the `tag` job runs on `pull_request: closed` (`tag-on-regen-merge.yml:30-33`), whose ref is `refs/pull/N/merge` (U), which a "protected branches" policy would reject. So any workflow file on any same-repo branch can request the `release` key; only the owner's approval stands between. Who: a writer (owner; the App cannot push workflow files without `workflows` permission). **I** matters for sup-01 (a): the release App's key is safest in an env restricted to `main`. **Fix:** trigger tagging on `push` to `main` (or `workflow_run`) and restrict `release` to `main`; or accept and record. Not a duplicate of sup-01. |

No other gap found in S's scope: the `${{ }}`-in-`run:` claim and the
pull_request_target claim re-read and hold (`dependabot-auto-merge.yml`,
`tag-on-regen-merge.yml:71-72`, `:146-148`); merge methods squash only
(**M** `gh api repos/…` `allow_merge_commit/rebase: false`), so the
`merge_commit_sha` reasoning (`:75-83`) holds.

## Unit G — verdicts

| ID | Unit sev → verified | Verdict | Evidence | Fix comment |
| --- | --- | --- | --- | --- |
| CR-P1-data-50 | medium → **medium** | confirmed | **M** `2026.10.4:components/mqtt/infrared.py:76-80` dispatches on `config_value[CONF_SCHEMA]`, `:83-86` `INFRARED_BASE_SCHEMA` `Required(CONF_SCHEMA)`, `:90`, `:100` variants carry `Required(CONF_SCHEMA)`; `mqtt/const.py:56` `CONF_SCHEMA = "schema"`. `2026.11.3:infrared.py:91-93` `TaggedUnion(CONF_SCHEMA, …)`. **M** `extract.py:442-444` returns the literal `"device_class"`; `data/mqtt.json` infrared `discriminator: "device_class"`, both variants have `schema` `required: true` and no `device_class` key; `hacatalog_test.go:152` pins it. A wrong fact at the pin in a data artefact, pinned by its own test; consumer (go-hamqtt) validation of infrared silently degraded. Latent (no infrared publisher), but this is the catalog's core job → medium. | Smaller fix than reading probatio's TaggedUnion tag (attribute unverified; at 10.4 the dispatch is a plain function, not a TaggedUnion): every dispatching MQTT platform in core uses `CONF_SCHEMA`, so `_platform_variants` returns `mqtt_const.CONF_SCHEMA` for the mapping path too, and the **guard is the self-consistency test** G proposes (discriminator is a `required` key of every variant and each variant's name is its allowed value). The test is what catches a future change; reading the attribute adds risk for no extra bite. hadiff will call the discriminator change additive today (gen-55 (c)) — say so in the release note. |
| CR-P1-data-51 | medium → **low** | downgraded | **M** `2026.10.4:components/number/const.py:539` `AQI: {None}`, `:594` `PH: {None}`, `:599` `POWER_FACTOR: {%, None}`; `util/unit_conversion.py:951-956` unitless `VALID_UNITS ∋ None`; `extract.py:88-94` drops `None`; `data/relations.json` aqi `[]`, ph `[]`, power_factor `["%"]`; `units.json` unitless `["%","ppb","ppm"]`; `sensor.json` keeps `null`. **Refuted part:** "MQTT `number` validates against `DEVICE_CLASS_UNITS`" — `2026.10.4:components/mqtt/number.py:70-82` `validate_config` only rewrites ambiguous units and checks min ≤ max; `DEVICE_CLASS_UNITS` appears in `number/__init__.py:37` and `websocket_api.py:32-34` only. So Home Assistant does not refuse a unitless `power_factor` number over MQTT. **M** grep: no consumer (go-hamqtt, go-hamapping, go-ha2fabric) reads `NumberDeviceClassUnits` or `Converters`. Who/what: nobody today; effect a lossy table, not a refused payload → low. | Right in substance; smaller: keep `None` as JSON `null` (as Stage 0's `sensor.json` already does), which Go decodes to `""` — one spelling across tables with no new helper semantics beyond "don't skip None"; doc on the three fields that `""` = no unit, absent key = unconstrained. Test as proposed. |
| CR-P1-gen-52 | medium → **medium** | confirmed | **M** `2026.10.4:components/mqtt/schemas.py:81-83`, `:99` `Exclusive(…, "availability")` (in the common schema → every platform); `image.py:67-68` `Exclusive(…, "image_topic")`; `fan.py:144-149`, `climate.py:309-314`, `humidifier.py:123-128` `Inclusive` pairs ("must be used together", `fan.py:142-143`). **M** `extract.py:219-222` records only `type(marker).__name__ == "Required"`; `hacatalog.go:68` doc. These are declarative markers (same class as `Required`), not `validate_*` control flow, so "data, not policy" admits them. Who: a bridge author emitting `availability_topic` and `availability`, or a preset topic without the list; effect: Home Assistant drops the whole entity while every consumer that checks against the catalog passes it → medium. | Right. **U** attribute names: voluptuous has `Exclusive.group_of_exclusion` / `Inclusive.group_of_inclusion`; probatio (fork) not checked — the extractor must `_fail` if the marker class is Exclusive/Inclusive but the attribute is missing. Note for the impl: voluptuous checks inclusion against the input before defaults, so `preset_modes`' `default=[]` does not satisfy the pair (U). hadiff: an appearing group is breaking only after gen-55 — ship gen-52 and gen-55 together or the first release with groups is called additive. |
| CR-P1-conc-53 | low → **low** | confirmed (sample) | **M** `hacatalog.go:202-214` returns `t.value` (maps/slices shared), `:19-20` "treat them as read-only". Probe not rerun (reading suffices). | Deep copy on every `Load*` is a behaviour/perf change for a documented contract; the cheaper option (hard contract + race note) is acceptable for v0. Owner's call; the `Platforms` var → func is the real break. |
| CR-P1-doc-61 | low → **low** | confirmed (sample) | **M** `CLAUDE.md:72-74` "discards a whole discovery config"; `2026.10.4:components/mqtt/sensor.py:140-142` rewrites the unit through `AMBIGUOUS_UNITS` before the check `:144-154`; `mqtt/number.py:72-77` likewise. | Right. Coordinator-only file (`CLAUDE.md` fixes) — note for the fix wave. |
| CR-P1-gen-68 | note → **note** | confirmed, **citation corrected** | **M** `gen_vocab.go:224`, `:444` `…Pm4`; `initialisms` lacks `pm4` — but at `script/internal/vocab/vocab.go:66-70`, not `:276-281` (the file has 148 lines). | Right. |
| CR-P1-test-70 | note → **note** | confirmed (sample) | **M** `hacatalog_test.go:119` (< 4 keys); `data/mqtt.json` `device_automation` 4 keys, `tag` 6. | Right. |

**Citation slips in G (no new finding, corrected here):** `script/internal/vocab/vocab.go`
is 148 lines; G's cites `:244-272` (`vocab.List`, test-69) is `:35-…`, `:263`
(`ColorMode` doc, data-56) is `:54`, `:276-281` (initialisms, gen-68) is
`:66-70`. The facts hold at the corrected lines.

**Duplicates:** none between S and G. G gen-54 is a residual of CR-P0-gen-20
and G doc-60 of CR-P0-sup-01 (both name the old ID — correct). G doc-65 and
S doc-20 touch the same `CLAUDE.md` table (different rows; one edit).
data-59 is the material of decision 14's design, not a separate defect.

### Decision 14 design

- **Core's rule as stated — confirmed (M):** `2026.11.3:components/mqtt/schemas.py:300`
  `Optional(CONF_COMPONENTS)`, `:303` `Optional(CONF_CHILD_DEVICES): [_CHILD_DEVICE_DISCOVERY_SCHEMA]`,
  `:319-328` "At least one of 'components' or 'child_devices' is required",
  `discovery.py:365` applies it after the schema; `:289-295` child schema
  with `Required(CONF_COMPONENTS)` and platform `In(ENTITY_PLATFORMS)`
  (`:282-287`); bundle `device` = strict `MQTT_DEVICE_INFO_SCHEMA` (`:205-211`,
  `:299`), per-entity `MQTT_ENTITY_DEVICE_INFO_SCHEMA` gains `child_device`
  (`:193-201`); `extract.py:526-528` reads the per-entity one. The cause of
  the stall (only `TestDeviceBundleSchema`, `hacatalog_test.go:178-187`) holds.
- **Minimal? No — trim it.** What the catch-up needs:
  1. `TestDeviceBundleSchema` pins the rule, not the flag (as G's point 4,
     first two bullets);
  2. `device_discovery_required_one_of = [["child_devices","components"]]`,
     verified against core's validator as G designs (the probe makes the
     declaration fail closed — that is what keeps it "data" and not a
     hand-port; without the probe it would be policy copied from a
     `validate_*` function, which `CLAUDE.md` "What cannot be generated"
     excludes);
  3. `bundle_device_info_schema` — needed, because otherwise the catch-up
     advertises `child_device` as legal in a bundle's device block, a wrong
     fact the catch-up itself introduces.
  Defer: `child_device_discovery_schema`, `entity_platforms` (data-59) and
  `device_info_required_one_of` — additive, not blockers, already hand-ported
  in go-hamqtt (`discovery/inspect.go:117-130`); they can land with the
  consumer wave or phase 2. That is two tables + one field + the test instead
  of four tables + two fields.
- **Order** (a)→(b)→(c) is right; (a) regenerated at 2026.10.4 must show only
  the new keys (and data-50/51/gen-52 changes) in one PR so `reproduce.yml`
  sees matching tables.
