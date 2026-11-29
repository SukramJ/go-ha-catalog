# Phase 0 — verification (go-ha-catalog, held)

Held: discusses held rows (threat model, `phase-0-evidence-held.md`). Untracked
(`held/` in `.git/info/exclude`). Written 2026-11-29 by the phase-0 verifier
(Opus), read-only: no tracked file changed, no setting changed, nothing
committed. Probes and replays ran in a `git archive HEAD` export under
`…/scratchpad/verify-p0/` (`cat/`, `stamp/`, `nv/`, `core/`, `logs/`).
`make check` and repo-wide lint **not** run (`CLAUDE.md:188`).

- **HEAD:** `review/p0` at `2c7704f` (baseline `af2e23b`); code identical to
  the baseline except `script/gen/fuzz_test.go` (committed in `36817f7`).
- **Inputs:** `phase-0-evidence.md` (01–19), `held/phase-0-evidence-held.md`
  (gen-07), `held/phase-0-fuzz-seeds/`, `held/threat-model.md` (20–49).
- **Marks:** **M** measured (line read at HEAD, command run, `gh api`/`gh run`
  read on 2026-11-28/29), **I** inferred.
- **Scope:** every high and medium; lows gen-03, gen-07, sup-23, gen-22 and
  (verifier's choice) sup-31; the consumer count; the cause of the stall.

## Verdicts

| ID | Author | Verdict | Severity |
| --- | --- | --- | --- |
| CR-P0-sup-20 | threat model | confirmed | high |
| CR-P0-sup-21 | threat model | confirmed | high |
| CR-P0-sup-22 | threat model | severity changed | medium → **low** |
| CR-P0-sup-24 | threat model | confirmed with corrections (poisoning conditions measured) | medium |
| CR-P0-sup-25 | threat model | confirmed | medium |
| CR-P0-sup-27 | threat model | confirmed | medium |
| CR-P0-sup-29 | threat model | duplicate of sup-01 (merged, struck) | — |
| CR-P0-sup-36 | threat model | confirmed with corrections (wider than the catalog) | medium (upstream) |
| CR-P0-gen-20 | threat model | confirmed | medium |
| CR-P0-sup-01 | evidence | confirmed with corrections (cause measured; survivor of sup-29) | medium |
| CR-P0-gen-03 | evidence | confirmed (seeds replayed red) | low |
| CR-P0-gen-07 | evidence (held) | confirmed with corrections (fail closed for code; survivor of gen-21) | low |
| CR-P0-gen-21 | threat model | duplicate of gen-07 (merged, struck) | — |
| CR-P0-sup-23 | threat model | confirmed | low |
| CR-P0-gen-22 | threat model | confirmed | low |
| CR-P0-sup-31 | threat model | confirmed with corrections (line refs; measured) | low |
| CR-P0-data-50 | verifier (new) | new | low |

Duplicates: **sup-29 → sup-01** (sup-01 is lower and carries the logs, the
issue gap and the hadiff output; sup-29 adds only `README.md:15-16`, folded in
below). **gen-21 → gen-07** (gen-07 is lower and has the measured `sed`
failure; gen-21 adds the second sink, the `// Code generated … from Home
Assistant %s` header in `script/gen/main.go:131-138`, and the version from
`homeassistant.const`, both folded in). Not duplicates, but one fix:
sup-26 (this repo) and MB-P0-sup-20 (go-modbus) are the same workflow line.

## CR-P0-sup-20 — high — confirmed

- M: `regenerate-on-ha-release.yml:56-60` checks out with `RELEASE_PAT`, no
  `persist-credentials` → default true (log line 43 of run 46153344391:
  `persist-credentials: true`); log lines 96-100 write
  `$RUNNER_TEMP/git-credentials-<uuid>.config` with `AUTHORIZATION: basic ***`
  and the `includeIf.gitdir` entries; lines 218-222 the same for `ha-core`
  with the job token (`contents: write`, `:34-36`).
- M: `:118-120` then runs `script/regenerate.sh`, which `pip install`s
  `$CORE/requirements.txt` (`regenerate.sh:39-41`) and runs `extract.py`
  with `PYTHONPATH=$CORE` (`:44-45`); the log shows core's camera module
  importing third-party `turbojpeg` in that step (log 2998-3011).
- I: any of that code reads both credentials. Ranking stands: the PAT is the
  owner's account (M: every regen PR authored and merged by `SukramJ`, #12-#19).

## CR-P0-sup-21 — high — confirmed

- M: `:129` builds hadiff from the working tree after "Regenerate", `:144`
  tests that tree, `:157` removes only `ha-core .venv`, `:177` `git add -A`,
  `:184` pushes with the PAT, `:219-220` arms auto-merge.
- M: `main` protection: 0 required approvals, `enforce_admins: false`, checks
  `lint`, `test ×3`, `codeql (go)` (app 15368). Regen PRs #12, #14, #15, #17,
  #19: author and merger `SukramJ`, 0 reviews; #19 touched exactly
  `data/snapshot.json`, `gen_vocab.go`, `hacatalog.go` — so a path allow-list
  of those plus `data/*.json` matches every past regen PR.
- M: `tag-on-regen-merge.yml:36-39` tags on `startsWith(head.ref, 'regen/')`,
  `:91` builds hadiff from `main` (the merged tree), `:128-129` tags and pushes
  with the PAT.
- I: severity high because the precondition is the same realistic one as
  sup-20 (a PyPI or core compromise) and the outcome is code in ten consumers
  with no human in the path; the eight consumers' explicit go-ha-catalog
  exclusion (M, sup-36) only shows them a `go.mod` diff.

## CR-P0-sup-22 — medium → low — severity changed

- M: core tags are lightweight (`git/refs/tags/2026.10.4` and `…/2026.11.3` →
  `type: commit`), core rulesets cover only branches `dev`, `master`, `rc`,
  release `2026.11.3` `immutable: false`; `data/snapshot.json` records
  `ref`/`version` only; `:74`, `:95` resolve and check out by name.
- I (why lower): moving a core release tag needs push rights in core, which
  already let the attacker ship code at a tag (sup-20/21). The finding's own
  harm is lost provenance and irreproducibility, not a new capability. The fix
  (resolve to a SHA, record it in `snapshot.json`) is cheap and is the anchor
  test-20 needs, so it stays in the phase-0/1 fix set. Hold with sup-20.

## CR-P0-sup-24 — medium — confirmed with corrections

The poisoning step was inferred; the cache plumbing is now measured.

- M (keys): `gh api …/actions/caches` lists one Linux Go key on `refs/heads/main`:
  `setup-go-Linux-x64-ubuntu26-go-1.27.4-2c1204af…` (created 2026-11-26 04:16,
  last accessed 2026-11-28 14:12), plus macOS/Windows keys and PR-scoped
  copies (`refs/pull/27/merge`). The key is runner OS + image + Go version +
  a hash; the October key was `…-ubuntu24-go-1.27.3-ef2e9d8e…`, so it rotates
  on every runner-image or Go bump.
- M (who restores): the regen job (run 46153344391, log 2897-2902: `Cache mode:
  write`, hit, restored); the release job on tag `v0.4.0` (run 45754114141,
  log 27, 161-165: `Cache mode: write`, same key, restored); the tag job (run
  40182451392, 2026-10-25: `Cache mode: read`, restored the then main key).
  All three use `cache: true` (`regenerate…:99-104`, `tag-on-regen-merge.yml:55-59`,
  `release-on-tag.yml:36-40`).
- M (when the regen job writes): on a hit it does not save (run 40182153657
  post step: "Cache hit occurred on the primary key …, not saving cache"). It
  saves only on a primary-key miss and only when the job succeeds (the 24
  failing runs saved nothing).
- I (attack): two routes. (a) The first successful regen run after a key
  rotation (image/Go bump, or 7-day eviction) on which no CI push ran first
  saves a cache the peer's code had written into `~/.cache/go-build`; the tag
  job (with the PAT persisted) and the release job then build hadiff/tests
  from it; Go trusts its build cache. (b) Directly with the runner's cache
  token (published "Cacheract" technique), any key, any time. (b) needs no
  rotation but the same code execution as sup-20. Medium stands: it is
  persistence beyond one run (survives a PAT rotation), not a new entry point.
- Correction: the release job also runs with `Cache mode: write` (tag-push
  event), so it is a writer too, not only a reader.

## CR-P0-sup-25 — medium — confirmed

- M: `dependabot-auto-merge.yml:4`, `:12`, `:18-20` (non-major → `gh pr merge
  --auto`); `dependabot.yml:27-42` groups all actions, cooldown 7 days.
- M: eight github-actions PRs merged by `app/github-actions` (#4, #7, #10, #16,
  #20, #22, #25, #26); #26 bumped `actions/setup-go` and #25
  `softprops/action-gh-release`, both of which run in PAT-bearing or
  `contents: write` jobs here.
- I: a compromised action release that outlives the cooldown runs beside the PAT.

## CR-P0-sup-27 — medium — confirmed

- M (`gh api`, 2026-11-28): rulesets `[]`; `immutable-releases`
  `{"enabled":false}`; `enforce_admins: false`; `sha_pinning_required: false`,
  `allowed_actions: all`; environments 0; secret `RELEASE_PAT` (created
  2026-09-09, updated 2026-09-27).
- I: the proposed calls are well-formed; a tag ruleset with
  `update`/`deletion`/`non_fast_forward` and no bypass still lets the tag job
  create new `v*` tags (creation is not restricted).

## CR-P0-sup-29 — duplicate of sup-01

Folded into sup-01; its README point and its fix go there.

## CR-P0-sup-36 — medium (upstream) — confirmed with corrections

- M: `go-hamapping/.github/workflows/dependabot-auto-merge.yml:12`, `:18-19`
  (main `4ccde12`): actor gate, every non-major merged; no go-ha-catalog
  exclusion. go-hamqtt and go-keba2mqtt carry
  `!contains(…dependency-names, 'go-ha-catalog')` (M, grep).
- M (wider than the row): go-hamapping #35 "bump go-hamqtt from 0.39.0 to
  0.40.0" was auto-merged on 2026-11-21: family libraries in v0 move by
  "minor" and pass the major gate, so the gap covers go-hamqtt (and any
  family module) too, not just the catalog.
- M (mitigation): go-hamapping has no tag automation (`release-on-tag.yml`
  only) and requires `build`, `lint`, `test ×3`, `codeql`, `security` checks;
  a removed Go constant fails its build. What slips through is data-only change
  (gen-22) until the owner's next manual tag.
- Status upstream (go-hamapping review); the fix is the family Dependabot sweep.

## CR-P0-gen-20 — medium — confirmed

- M: `_resolve` prints `! …` and returns None (`extract.py:308-319`); the same
  report-and-continue at `:367-368`, `:405-406`, `:444-446`, `:477-479`,
  `:531-532`; `script/gen/main.go:150-153` warns and skips a missing
  vocabulary; `hacatalog_test.go:288-291` checks 4 of the 27 keys in
  `data/enums.json` (27 measured).
- M: hadiff makes a vanished vocabulary `removed` → `major`
  (`script/hadiff/main.go:65-87`); `next-version.sh:48` → `v0.(n+1).0`;
  `tag-on-regen-merge.yml:101-129` tags without a human.
- I: a missing native lib or upstream rename triggers it; the 2026-11-28 log
  shows a camera-import `RuntimeError` that happened not to hit a target.

## CR-P0-sup-01 — medium — confirmed with corrections (survivor of sup-29)

- M: 24 consecutive scheduled failures 2026-11-05 (`42033538809`, core
  `2026.11.0`) to 2026-11-28 (`46153344391`, `2026.11.3`); last success
  2026-11-04. Both logs: `hacatalog_test.go:158: device bundle key
  "components" is optional — want required`; hadiff JSON `verdict: additive`,
  `bump: minor`, `added: null`, `removed: null`, `data_changed: true`.
  `gh issue list --state all`: no issue at all.
- **M, the cause (was I):** core's `homeassistant/components/mqtt/schemas.py`
  at `2026.10.4:217` has `probatio.Required(CONF_COMPONENTS)`; at
  `2026.11.0:271` and `2026.11.3:300` it is `probatio.Optional(CONF_COMPONENTS)`,
  beside a new `Optional(CONF_CHILD_DEVICES)` (`:303`); the "at least one of
  `components` or `child_devices`" rule moved into
  `validate_device_discovery_components` (`schemas.py:319-328`), applied in
  `discovery.py:365`. The extractor reads core correctly; the test pins a fact
  that no longer holds. Read via `gh api …/contents/…?ref=<tag>` (files only).
- Folded from sup-29: `README.md:15-16` still says "regenerated automatically
  on every stable Home Assistant release".
- Fix (unchanged plus): failure step that opens/updates one issue; README
  sentence; the test update belongs with data-50.

## CR-P0-gen-03 — low — confirmed

- M: seeds copied from `held/phase-0-fuzz-seeds/` into the export;
  `go test -run FuzzAdditiveKeepsConstants ./script/gen` → FAIL on both:
  `["0"] + ["\x000  "]` changes `VocabN0`; `["heat_cool"] + ["heat-cool"]`
  changes `VocabHeatCool` to `"heat-cool"`.
- M: mechanism read: `writeType` sorts and keeps the first value per
  identifier (`script/gen/main.go:181-192`; `-` 0x2D sorts before `_` 0x5F);
  hadiff keys identities on raw values (`script/hadiff/main.go:122-145`), so
  it sees only an addition → `minor` → patch tag.
- I: low (no collision at the pin; `make generate` printed none).

## CR-P0-gen-07 — low — confirmed with corrections (survivor of gen-21)

- M: `script/regenerate.sh:52-53` reads `version`/`ref` from
  `data/snapshot.json`, `:60-61` `sed`s them between Go quotes unescaped;
  `extract.py:542-555` takes `ref` from `git describe --tags`.
- M: `git check-ref-format` accepts `tags/a";var(_=0)`, `a{b}`, `a+b=c;d`,
  `a&b`, ``a`b``; rejects `a/**/b`.
- M (new): in an export, REF `x"+"y` stamps `const SnapshotRef = "x"+"y"`,
  which compiles (value `"xy"`); REF `x";var(_=func()int{panic(0)}());var(_="`
  stamps a line `go vet` rejects (`expected 'IDENT', found 'var'`).
- I (correction to "whether one exists is open"): a code-carrying payload
  needs either whitespace or `/**/` between keywords (forbidden in refs or
  breaking the `sed` delimiter) or a closing `)` after the stamp's final `"`,
  which the line cannot supply. So the stamp is fail closed for code (gofmt
  and `go test` stop the job) and open only for changing the string value.
  Robustness (`/`, `&`, `\` corrupt or abort the stamp) remains the main
  defect. Low stands.
- Folded from gen-21: the second sink `script/gen/main.go:131-138` (header
  comment, `%s` of `snapshot.Version`), and `version` comes from
  `homeassistant.const` (`extract.py:543`).

## CR-P0-sup-23 — low — confirmed

- M: `:66` passes the input through `env`, `:69-70` uses it unvalidated, `:95`
  checks out `ref:` that value, `:173` names the branch `regen/ha-<input>`;
  `:83` interpolates `github.event.inputs.force` inline (typed boolean, `:31`).
- I: checkout resolves a branch, `refs/pull/N/head` or a SHA (action source,
  not re-read). Owner-only trigger (sole collaborator, M via settings): low.

## CR-P0-gen-22 — low — confirmed

- M: `script/hadiff/main.go:9-17` documents the narrow rule on purpose; `:84-92`
  maps any data-only change to `additive`/`minor`; the stall itself is the live
  example (a `required` flip reported as `additive`, see sup-01).
- Owner choice stands (separate verdict vs. release-notes listing).

## CR-P0-sup-31 — low — confirmed with corrections

- Correction: `script/next-version.sh` has 58 lines; the cited `:76-86` and
  `:91-115` do not exist. Real lines: tag list `:25`, parse `:32-33`, MAJOR
  check `:35-45`, mapping `:16-17` (comment) and `:47-49`. The same wrong
  citation appears in sup-36's analysis and doc-20 (`next-version.sh:76-86`).
- M (scratch repo, tags `v0.4.0`, `v0.5.0-rc1`): `--sort=-v:refname` puts
  `v0.5.0-rc1` first; `next-version.sh minor` exits 1 (`rc1 ist nicht
  gesetzt`, `set -u` on `0-rc1`), so a patch release fails closed;
  `next-version.sh major` prints `v0.6.0`, skipping `v0.5.0`. With a stray
  `v0.9.0`, `minor` prints `v0.9.1`.

## CR-P0-data-50 — low — new: the 2026.11 device-bundle rule is not representable

- M: at `2026.11.3`, `DEVICE_DISCOVERY_SCHEMA` has `components` and
  `child_devices` both optional (`schemas.py:297-311`); the requirement "at
  least one of the two" is a post-validator (`schemas.py:319-328`,
  `discovery.py:365`). `extract.py` dumps only the schema
  (`extract.py:503-504`, `collect_schema`); `data/mqtt.json` has no
  `child_devices` today (grep).
- I: relaxing `TestDeviceBundleSchema` to let the pipeline catch up would
  publish "`components` optional" with no trace of the either-or rule; a
  consumer that validates a bundle against the catalog would accept a bundle
  Home Assistant rejects (the silent-discard trap of `CLAUDE.md`).
- Fix (phase 1 G): model the either-or (e.g. a `required_one_of` field in the
  device schema table, or a documented constant), add `child_devices`, then
  change the test to assert the rule rather than the flag.

## Consumer count

- M: `grep 'sukramj.dev/go-ha-catalog ' */go.mod` over the siblings: 11 hits,
  one of them `go-ha2fabric-review` (a worktree of go-ha2fabric, `.git` is a
  file). **Ten** consumer modules, all `v0.4.0`, none `// indirect`:
  openccu-loom, go-hamqtt, go-hamapping, go-ha2fabric, go-daikin2mqtt,
  go-homeconnect2mqtt, go-keba2mqtt, go-zendure2mqtt, go-mtec2mqtt,
  go-unifi2mqtt. The threat model is right; the plan's "eleven"
  (`README.md`, intro) is the worktree double count. `CLAUDE.md:26` and
  `hacatalog.go:11` ("six") are wrong too (doc-20).

## Not sampled

sup-26, sup-28, sup-30, sup-32 … sup-35, test-20, doc-20 (except the count),
and the evidence lows/notes other than gen-03/gen-07: not re-verified; they
are verified by their fixes' red tests per the plan.

## Public or held

Must stay **held** until their fix merges: sup-20, sup-21, sup-22, sup-23,
sup-24, sup-25, sup-27, sup-28, gen-07 (with gen-21), and sup-26 (kept held
for consistency with go-modbus MB-P0-sup-20: same workflow line, one family
sweep). gen-07 could be published early (fail closed for code, measured
above); recommended to keep it with the sup-20 fix anyway.

May be **public** now: sup-01 (with sup-29), sup-36, gen-20, gen-03, gen-22,
sup-30, sup-31, sup-32, sup-33, sup-34, sup-35, test-20, doc-20, data-50, and
every row of `phase-0-evidence.md` already public.
