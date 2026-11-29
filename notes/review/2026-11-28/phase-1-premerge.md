# Phase 1 — pre-merge read of the fix wave (go-ha-catalog, held)

Held: discusses CR-P1-sup-01/-02/-03 and the settings script. Untracked
(`held/` in `.git/info/exclude`). 2026-11-29, phase-1 verifier (Opus),
read-only: nothing changed or committed, `gh` GETs only, no `make check`, no
repo-wide lint. Package tests and one benchmark ran in a `git archive HEAD`
copy (`…/scratchpad/verify-pm-cat/`).

- **HEAD:** `review/p1` at `1790261` (91c578b..HEAD: 28 commits incl.
  `ec2f2ec` lint, `1790261` coordinator notes); branch **not pushed**
  (`git ls-remote origin 'refs/heads/review/*'` empty), no open PR.
- **Run:** `GOMAXPROCS=2 go test -p 2 -count=1 . ./script/...` → 4 × ok.
  Data spot checks (python over `data/`): infrared discriminator `schema`;
  `device_discovery_required_one_of` `[]` and `device_info_required_one_of`
  `[["connections","identifiers"]]` at 2026.10.4 (as designed); exclusive
  `availability` on 30 platforms, `image_topic` 1, inclusive `preset_modes`
  2, `available_modes` 1; number aqi/ph `[""]`, power_factor `["","%"]`;
  `supported_color_modes`, vacuum and alarm `supported_features` carry
  `allowed`.

## Medium or above

None. The workflow rework closes sup-01 (workflow half), sup-02 and sup-03
as the verifier's fix comments asked; sup-01 is only effective once the
settings run (below).

## Rows claimed fixed — checked

| Row | Verdict | Evidence |
| --- | --- | --- |
| sup-01 (held) | workflow half closed; settings half open | `regenerate-on-ha-release.yml:167-250` `build` (no env, `contents: read`, Go/gofumpt here), `:255-307` `push` (env `regen`, checkout `persist-credentials: false`, token only in a one-off `extraheader`, `:345-353`); `tag-on-regen-merge.yml:163-173` release App key (`RELEASE_APP_*`) in env `release`, push via `extraheader` `:221-223`. Effective only after `phase-1-settings.sh` steps 1–3 and the release App's secret/variable exist (not in the script — see S-1). |
| sup-02 (held) | closed | `:110-117` base = `next-version.sh --latest`, skip when a `v*` tag contains the commit; `:156-161` concurrency on the `tag` job only; `:197-200` stale-base and already-released checks. Residual: CR-P1-sup-152. |
| sup-03 (held) | workflow closed; cache deletion = settings step 5 | `ci.yml` ×4, `codeql.yml` `cache: false`. |
| sup-20, -21, -22, -25, -27, -28, -100, gen-20, doc-20, -21 | closed | `stamp.sh` reads `GOFUMPT_VERSION` from the Makefile + `TestGofumptHasOnePin`; report-failure in tag and reproduce workflows; `release-on-tag.yml` verify job read-only, `gh release create --verify-tag`; `reviewers` gone; `take-data.sh:33-36` keys/version/ref/commit; container target; venv keyed by commit (`regenerate.sh` makes `CORE` absolute first, so the commit key is used); `tables.txt` one list; push trigger for env `release`. |
| data-50, gen-52, gen-54, decision 18 | closed | `extract.py` `_platform_variants` returns `CONF_SCHEMA` and fails a variant that does not require it; `GROUP_MARKERS` with `_fail` on a missing group attribute; `_require` everywhere, `table()` fails empty; probes call core's validators (`validate_device_has_at_least_one_identifier` read at both tags, `2026.10.4:schemas.py:123-130`, `2026.11.3:…:133-140`; `validate_device_discovery_components` `2026.11.3:…:319-350` — the probe payloads pass/fail as intended). Tests `TestDispatchingPlatforms`, `TestExclusiveAndInclusiveGroups`, `TestDeviceBundleSchema`. |
| data-51, data-56 | **fixed in data, no guard** | No test pins either (grep: no `NumberDeviceClassUnits`/`Converters`/`supported_color_modes`/`supported_features` in the tests); the coordinator's table says "— (data)". → CR-P1-test-154. |
| conc-53, api-57, gen-55, gen-67, gen-68, test-69, test-70, doc-* | closed (read, tests green) | — |

## New

| ID | sev | Finding | Fix |
| --- | --- | --- | --- |
| CR-P1-sup-150 | low | **The split re-reads main in `push`, so a regeneration can silently revert a `hacatalog.go` change.** `build` checks out `main` (`:176-180`) and uploads the whole `hacatalog.go`; `push` checks out `main` again (`:275-281`) and copies it over (`:307`). A commit to `hacatalog.go` (the hand-written API, not just the stamp) landing between the two checkouts (minutes: `go test -race` runs in between) becomes the regen branch's base, the branch carries the old file, and the squash merge reverts it; the classify path check admits `hacatalog.go`. Introduced by `7dddfa1` (one job before). Rare, silent. | `build` outputs `git rev-parse HEAD`; `push` checks out that SHA (`ref: ${{ needs.build.outputs.sha }}`) and branches from it. |
| CR-P1-sup-152 | note | **An older approval makes the newer tag run fail.** Run A waits for approval holding `tag-regen`; run B (diff from the same base, covering A+B) queues. Approving A tags A; B then fails `:199` (base moved) → issue. Correct and loud, but the way out ("Re-run all jobs" of B, not "re-run failed", so classify recomputes the base; or reject A first) is written nowhere. A replaced pending run ends `cancelled`, which `report-failure` (`failure()`) does not report — harmless by the comment `:156-158`. | One comment line in the workflow and `CLAUDE.md` "Versioning and release". |
| CR-P1-sup-153 | note (U) | **A push whose PR lookup comes back empty is silently not tagged.** `:63-74`: `commits/{sha}/pulls` empty → `release=false`, success, no issue. U: whether the association can lag the push event. The next regen covers it (base = last release), but a last regeneration before a quiet period stays untagged unnoticed. | If the commit's author is the regen bot and no PR is found, fail (→ issue) instead of skipping. |
| CR-P1-test-154 | low | **data-51 and data-56 have no standing guard** (README "Done": one guard per defect class). Reverting `_unit_strs` or the list descent passes every test. | G's `TestNoUnitIsAUnit` (number aqi/ph `== [""]`, power_factor ⊇ {`""`,`%`}, converters unitless ∋ `""`) and a test that light json `supported_color_modes`, vacuum and alarm `supported_features` carry `Allowed`. |
| CR-P1-api-155 | low (consumer wave) | **Deep copies cost 0.33 ms and 287 KB per `LoadMQTT`** (M: `BenchmarkLoadMQTTClone`, 329 288 ns/op, 286 720 B/op, 250 allocs). Per-lookup callers: go-hamapping `value.go:85` (`catalogDefault`, per key), `binding.go:135` (`LoadFeatures`), go-ha2fabric `internal/adapt/command.go:367` (per command key), go-hamqtt `discovery/validate.go:495` (`loadTables` per call). CHANGELOG says "load once and keep the result". | Put the four call sites on the lift-wave list (load once into a package var / `sync.OnceValue`). |
| CR-P1-sup-151 | note | **`EXTRACT_TO` copies through symlinks the container wrote.** `regenerate-container.sh:82-85` `cp "$OUT"/* "$EXTRACT_TO"/` before any check; GNU `cp` follows a symlink given as an argument, so code in the extraction container can make the host copy any readable host file into `EXTRACT_TO` (local only; no network in run B). The default path runs `take-data.sh`, which refuses non-regular files. | Run the `find ! -type f` check first, or `cp -P`. |
| CR-P1-sup-156 | note | The regen PR subject still says "(vocabulary removals)" for `major` (`:333`); hadiff's breaking class now includes tightened data facts, and the tag subject says "breaking catalog changes" (`tag-on-regen-merge.yml:209`). | Same wording in both. |
| CR-P1-sup-157 | note (U) | Dependabot's `docker` ecosystem on `/script` must find `Dockerfile.regen`; U whether its file matcher takes that name. | Check Dependabot's update log after the merge; rename to `Dockerfile.regen` if it reports no manifest. |

## Settings (`held/phase-1-settings.sh`) — checked

- **S-1 (blocking for the first tag):** the header says "AFTER creating the
  release App (step 0 in phase-1-settings.md)", but there is **no
  `held/phase-1-settings.md`**, and the script never creates the variable
  `RELEASE_APP_CLIENT_ID` (repo variables today: `REGEN_APP_CLIENT_ID` only,
  M) or the secret `RELEASE_APP_PRIVATE_KEY` in env `release`, which
  `tag-on-regen-merge.yml:171-172` read. Write step 0 (App: contents write
  only, installed on go-ha-catalog only; then `gh variable set
  RELEASE_APP_CLIENT_ID`, `gh secret set RELEASE_APP_PRIVATE_KEY --env
  release`).
- **Step 1 ruleset PUT:** body shape matches go-modbus's live ruleset
  (rules creation/update/deletion/non_fast_forward; `RepositoryRole` actor
  5 = admin, `always`; M). The `Integration` actor id must be the App's
  numeric **App ID** (not the client ID, not the installation ID) — say so
  next to `RELEASE_APP_ID`.
- **Step 2:** right; between running it and the merge the old tag workflow
  cannot tag (intended).
- **Step 3:** reviewer id 5650106 = SukramJ (M `gh api users/SukramJ`);
  custom branch policy `main` matches the new `push` trigger. Right.
- **Step 5:** right, but CI on `main` keeps `cache: true` until this PR
  merges, so a push to `main` between the script and the merge re-seeds;
  re-run step 5 after the merge.
- **Step 6:** every non-GitHub action in use across the five repositories'
  default branches (M, `gh api …/contents/.github/workflows`):
  `dependabot/fetch-metadata` everywhere, `softprops/action-gh-release` in
  go-modbus, go-mqtt, go-hamqtt, and go-ha-catalog **only until this PR
  merges** (gone from `release-on-tag.yml` here). Allowing softprops in
  go-ha-catalog and go-hamapping is wider than needed; drop it there (the
  catalog's after the merge). Fork approval call right.
- **Order and disclosure:** `decisions.md` row 17, the workflow comments and
  `ci.yml`'s cache comment describe the open sup-01/sup-03 state. The branch
  is local, so this is fine **if steps 0–3 and 5 run before the branch is
  pushed** (the PR is public before it merges). Recommend that order.

## Other

- After the merge the daily cron regenerates the latest stable release on
  its own (no dispatch needed); its tag will wait for approval. Approving it
  before phase 2 converges contradicts decision 3 ("one tag at the end") —
  the owner rejects or leaves it waiting.
- Commit messages and tracked notes carry only `(held)` placeholders for
  sup-01/02/03; no held text leaked beyond decisions row 17 (above).
