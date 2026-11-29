# Threat model, phase 0 — go-ha-catalog (held)

Untracked (`.git/info/exclude`: `held/`). Holds open security items; published
with the pull request that carries their fix (README, "What is in this
directory"). Written 2026-11-28 by the phase-0 threat-model reviewer (Opus).
Read-only: no tracked file changed, no repository setting changed, no secret
value read. Every `gh api` call below that changes something is a proposal
for the owner and was **not run**.

Marks: **M** measured (read in the file at the pin, or returned by a read-only
`gh api` / `gh run` call on 2026-11-28), **I** inferred (reasoning from M facts
or from documented platform behaviour, not observed).

## 1 Pins

| Pin | Value | M/I |
| --- | --- | --- |
| Review HEAD | `038ac4d` (= baseline `af2e23b` + notes); all `file:line` below are at this HEAD, code identical to `af2e23b` | M |
| Repository | `SukramJ/go-ha-catalog`, public, owner `SukramJ` (user, id 5650106), sole collaborator (admin) | M (`gh api repos/…`, `…/collaborators`) |
| Home Assistant snapshot | `2026.10.4` (`hacatalog.go:33`, `:38`); core tag `2026.10.4` → commit `357cae5c598dfcd7a0ea7dc5b1facccd4ec6037b` (lightweight tag) | M (`gh api repos/home-assistant/core/git/refs/tags/2026.10.4`) |
| Home Assistant latest stable | `2026.11.3` → `92da9f154079459b9e547126f9bd9fce726de16a`, release `immutable: false` | M |
| actions/checkout | `3d3c42e5…` = `v7.0.1` | M (tag list) |
| actions/setup-go | `d8cbb804…` = `v7.1.0` | M |
| actions/setup-python | `6d4fd22b…` = `v7.1.0` | M |
| softprops/action-gh-release | `8a0cd651…` = `v3.0.4` (comment says `# v3`) | M |
| github/codeql-action | `33d7b85d…` = `v4.39.3` | M |
| dependabot/fetch-metadata | `25dd0e34…` = `v3.1.0` (no version comment, `dependabot-auto-merge.yml:17`) | M |
| Consumers of `sukramj.dev/go-ha-catalog` | 10 modules, all `v0.4.0`: openccu-loom, go-hamqtt, go-hamapping, go-ha2fabric, go-daikin2mqtt, go-homeconnect2mqtt, go-keba2mqtt, go-zendure2mqtt, go-mtec2mqtt, go-unifi2mqtt (the plan's prose says "eleven"; the eleventh `go.mod` hit is the `go-ha2fabric-review` worktree) | M (`grep go-ha-catalog */go.mod`) |

## 2 Assets

| # | Asset | Why it matters |
| --- | --- | --- |
| A1 | `RELEASE_PAT` (repo secret, created 2026-09-09, updated 2026-09-27) | Authenticates as the owner's personal account `SukramJ` (M: every regen PR is authored and merged by `SukramJ`, e.g. #19, #17, #15; the workflow comment quotes a 403 "denied to SukramJ", `regenerate-on-ha-release.yml:55`). Type (classic/fine-grained), scope and expiry are not readable (I). If classic `repo`, it writes every repository of the owner |
| A2 | The job `GITHUB_TOKEN` with `contents: write`, `pull-requests: write` (`regenerate-on-ha-release.yml:34-36`) | Push and PR rights on this repository for the job's lifetime |
| A3 | `main` and the `v*` tags | What the Go proxy serves; a tag once fetched is fixed in `sum.golang.org` for good (I, Go module docs) |
| A4 | The contents of `data/`, `gen_vocab.go`, `hacatalog.go` | Compiled into 10 consumer modules; `gen_vocab.go` and `hacatalog.go` are Go code, not data |
| A5 | The Actions cache of `refs/heads/main` | Restored by later jobs on main and on PRs (M: `gh api …/actions/caches` lists `setup-go-Linux-…` keys on `refs/heads/main`) |
| A6 | The developer machine (`make regenerate`) | Holds the owner's `gh` token, SSH keys, every sibling checkout |

## 3 Trust boundaries and actors

Decision 6: the caller (the consuming code, the owner) is trusted; the peer
is not. For this repository the peer is everything that arrives through the
regeneration pipeline.

| Actor | Trust | Reaches |
| --- | --- | --- |
| Owner `SukramJ` (admin, sole collaborator) | trusted | dispatch, push, tag, merge, settings |
| `home-assistant/core` maintainers and its tag/release state | **untrusted peer** | the checked-out tree, `requirements.txt`, `homeassistant/const.py`, every imported module, the tag name and `git describe` output |
| PyPI and every package HA pins (≈ 40 direct lines in `requirements.txt` at `2026.10.4` plus constraints; M by `gh api …/contents/requirements.txt`) | **untrusted** | code at `pip install` (sdist `setup.py`) and at import |
| Action authors (checkout, setup-go, setup-python, codeql, action-gh-release, fetch-metadata) | trusted at the SHA; a new SHA arrives through Dependabot | every workflow, including the three that hold the PAT |
| Dependabot | trusted bot, its PRs auto-merged | `.github/workflows/*` action SHAs |
| Fork contributors | untrusted | `ci.yml`/`codeql.yml` on `pull_request` (read-only token, first-time-contributor approval, M `actions/permissions/fork-pr-contributor-approval`), `dependabot-auto-merge.yml` on `pull_request_target` (gated) |

Boundary B1 (the critical one): inside the job `regenerate` the untrusted
peer's code runs **in the same job, on the same VM, after** both tokens were
written to disk. There is no boundary between A1/A2 and the peer.

## 4 Repository settings (read with `gh api`, read only)

| Setting | Value | M/I |
| --- | --- | --- |
| Rulesets | none (`[]`) | M |
| Classic protection on `main` | required checks `lint`, `test (ubuntu/macos/windows-latest)`, `codeql (go)`, all bound to app 15368 (GitHub Actions), `strict: true`; **required approvals 0**; `dismiss_stale_reviews: true`; `enforce_admins: false`; conversation resolution on; force push and deletion off; signatures off | M |
| Tag protection | none (no ruleset with `target: tag`; legacy endpoint 404) | M |
| Immutable releases | `enabled: false`; v0.4.0, v0.3.1, v0.3.0 `immutable: false` | M |
| Merge settings | squash only, `allow_auto_merge: true`, delete branch on merge | M |
| Actions | enabled, `allowed_actions: all`, `sha_pinning_required: false`; default token `read`; `can_approve_pull_request_reviews: false` | M |
| Environments | none | M |
| Secrets | Actions: `RELEASE_PAT` only; Dependabot: none; variables: none | M |
| Security | secret scanning on, push protection on, non-provider patterns off, validity checks off; Dependabot security updates on; vulnerability alerts on; private vulnerability reporting on; CodeQL default setup not configured (detects `actions`, `go`, `python`), advanced `codeql.yml` scans Go only | M |
| Hooks / deploy keys | none | M |

## 5 Per-surface analysis

### 5.1 `regenerate-on-ha-release.yml`

Triggers: `schedule` daily (`:22-23`), `workflow_dispatch` with `tag` and
`force` (`:24-32`). Only writers can dispatch, i.e. only the owner (M,
collaborators). Job gated on `github.repository_owner == 'SukramJ'` (`:44`).

1. **Secrets on disk before third-party code runs (M).**
   `:56-60` checks this repository out with `token: ${{ secrets.RELEASE_PAT }}`;
   `persist-credentials` is not set, so it defaults to `true`
   (`actions/checkout@v7.0.1 action.yml:52-54`). At this version checkout writes
   the credential as `AUTHORIZATION: basic <base64>` into a file
   `$RUNNER_TEMP/git-credentials-<uuid>.config` and points `.git/config` at it
   with `includeIf.gitdir` (`src/git-auth-helper.ts:46`, `:57`, `:64`,
   `:326-404`); it is removed only in the post step (`git-source-provider.ts:319-321`,
   `:367`). The run log of 2026-11-28 (run 46153344391) shows exactly these
   files for both checkouts (M). `:90-97` checks out core with the default token,
   i.e. the job's write-scoped `GITHUB_TOKEN`, persisted the same way into
   `ha-core/.git` (M, log). Then `:118-120` runs `script/regenerate.sh`, which
   runs `pip install --upgrade pip` (unpinned), `pip install -r
   "$CORE/requirements.txt"` and `pip install paho-mqtt==…`
   (`script/regenerate.sh:39-41`) and executes `extract.py` with
   `PYTHONPATH="$CORE"` (`:44-45`), whose first statement is `import
   homeassistant` (`script/extract.py:39`) and which imports dozens of
   integration modules (`:253-300`, `:461-531`). Any of that code can read
   both credentials (`git config --get-all http.https://github.com/.extraheader`
   in the workspace, or the file in `$RUNNER_TEMP`), and on a hosted runner it
   has `sudo` (I). → **CR-P0-sup-20**.

2. **Everything after "Regenerate" runs a tree the peer could change (M for
   the order, I for the attack).** `:129` builds `hadiff` from
   `./script/hadiff` of the working tree; `:144` runs `go test ./...` of the
   working tree; `:177` commits with `git add -A` (every change, every new
   untracked file not in `.gitignore`), `:184` pushes with the PAT, `:212-220`
   opens the PR and arms auto-merge with the PAT. So a peer that runs code in
   step "Regenerate" decides the verdict, the tests and the commit content,
   including `hacatalog.go` (hand-written Go), `gen_vocab.go`, tests and
   scripts. The only limit is whether the PAT may push `.github/workflows/*`
   (needs `workflow` scope or the fine-grained "Workflows" permission; I,
   unknown). → **CR-P0-sup-21**.

3. **What stands between core and a tag (M).** Required approvals 0 (§4);
   auto-merge armed by the PAT (`:219-220`); the required checks run the PR's
   own tree (`ci.yml:30-81`), which in a tampered PR is the attacker's tree;
   `tag-on-regen-merge.yml` tags on merge without a human (`:36-39`,
   `:101-129`); `release-on-tag.yml` publishes. No human sees the change
   before the tag. A second, structural point: the PRs are authored by the
   owner's own account through the PAT, so a "required review" rule could not
   be satisfied by the owner (GitHub forbids approving one's own PR) except by
   the admin bypass (`enforce_admins: false`). → **CR-P0-sup-21**.

4. **Core resolved and pinned by tag name only (M).** `:74` reads
   `releases/latest` `.tag_name`; `:95` checks out `ref:` that name; the
   extractor stamps `version` from `homeassistant.const` and `ref` from `git
   describe --tags` (`script/extract.py:542-555`), which at an exact tag is the
   tag name (M: `data/snapshot.json`, `"ref": "2026.10.4"`). No commit SHA is
   recorded anywhere. Core's tags are lightweight (M), core has rulesets only
   for branches `dev`, `master`, `rc` (M, `gh api repos/home-assistant/core/rulesets`),
   and its releases are `immutable: false` (M). A moved tag cannot be detected
   after the fact. → **CR-P0-sup-22**.

5. **The `tag` dispatch input (M).** Passed through `env: INPUT_TAG`
   (`:66`, used as `"${INPUT_TAG}"` at `:69-70`): no expression injection.
   But it is not validated: checkout accepts a branch (`dev`; unqualified names
   resolve to a branch first, then a tag, `src/ref-helper.ts:49-58`, `:120-123`),
   `refs/pull/<n>/head` (`ref-helper.ts:39-41`, `:103-106`; a fork's PR head
   in core), or a commit SHA (which in a fork network may exist only in a fork;
   I, documented GitHub behaviour). The resulting branch `regen/ha-<input>`
   (`:173`) is auto-merged and tagged like a release. The skip test compares
   the input with `SnapshotVersion` (`:83`), so a non-release ref always
   regenerates. `${{ github.event.inputs.force }}` is interpolated inline into
   `run:` (`:83`); the input is `type: boolean` (`:31`), so the value space is
   `true`/`false` (I: GitHub validates typed dispatch inputs). Trust: only the
   owner can dispatch, so this is operator error or a hijacked session, not a
   peer attack. → **CR-P0-sup-23**.

6. **Cache (M/I).** `setup-go` with `cache: true` (`:99-104`) restores and, on a
   successful job, saves the Go build cache under a key scoped to
   `refs/heads/main` (M: log "Cache mode: write", "Cache hit for:
   setup-go-Linux-x64-ubuntu26-go-1.27.4-2c1204…"; `gh api …/actions/caches`).
   The tag job (`tag-on-regen-merge.yml:55-59`) and the release job
   (`release-on-tag.yml:36-40`) restore the same key family and then `go
   build`/`go test` with it; the tag job holds the PAT. The Go build cache
   trusts its entries. Code that runs in "Regenerate" can write cache entries
   (I: either via the post-step save on a key miss, or directly with the
   runner's cache token, a published technique). → **CR-P0-sup-24**.

7. **Silent stall (M).** Every scheduled run since 2026-11-05 failed (24 runs,
   M `gh api …/actions/runs`). Cause in run 46153344391: HA `2026.11.3`
   regenerates, hadiff says `additive`, then `TestDeviceBundleSchema` fails:
   `hacatalog_test.go:158: device bundle key "components" is optional — want
   required`. The guard worked (no bad release), but nothing reports it beyond
   the default failure e-mail: no issue, no status, and the README still says
   the catalog is "regenerated automatically on every stable Home Assistant
   release" (`README.md:15-16`). Consumers run on `2026.10.4` vocabulary while
   HA ships `2026.11.3`. → **CR-P0-sup-29**.

### 5.2 `tag-on-regen-merge.yml`

* Trigger `pull_request: closed` on `main` (`:22-25`); job runs when merged and
  `head.ref` starts with `regen/` (`:36-39`). Any same-repository PR from a
  branch named `regen/…` is tagged, whatever it contains (M). A fork PR with
  such a branch name gets no secrets on `pull_request`, so the checkout with an
  empty `token` fails (I: `token` is required by checkout, `action.yml:12`
  default `github.token` is overridden by the empty expression) — fail closed.
  → **CR-P0-sup-30**.
* Checks out `main` with the PAT, persisted (`:46-53`); the merge commit is
  verified to be on `main` (`:72-75`, M). The verdict is recomputed from the
  landed diff by `hadiff` built from `main` (`:86-99`) — i.e. from the tree the
  merged PR may have changed (see 5.1.2).
* Version: `script/next-version.sh` takes the highest `v0.*` tag by
  `--sort=-v:refname` (`:91`), validates only `MAJOR` as numeric (`:101-106`),
  maps hadiff `major`→minor bump and `minor`→patch (`:113-115`). A stray tag
  (`v0.9.0` pushed by mistake, or a pre-release `v0.5.0-rc1`, which sorts
  above `v0.5.0` without `versionsort.suffix`) moves or breaks the next
  version (I for the arithmetic failure on `PATCH=0-rc1`). → **CR-P0-sup-31**.
* The tag is annotated and pushed with the PAT (`:128-129`) so that
  `release-on-tag.yml` fires (a `GITHUB_TOKEN` push would not; CLAUDE.md:103-110).

### 5.3 `release-on-tag.yml`

Fires on **any** tag push (`:9-12`), so any tag name the PAT or the owner
pushes becomes a GitHub Release; runs `go test` on the tagged commit (`:42-43`),
reads the snapshot into `GITHUB_ENV` (`:47-51`; single-line `sed` output, fixed
variable names: no env injection, M), uses `GITHUB_TOKEN` only (`:79-80`).
Checkout persists the write token (`:29-34`, default). `setup-go` cache on
(`:36-40`, see 5.1.6). Low risk on its own; covered by sup-24, sup-27, sup-31.

### 5.4 `dependabot-auto-merge.yml`

`pull_request_target`, `contents: write`, `pull-requests: write` (`:4-8`), gate
`github.actor == 'dependabot[bot]'` (`:12`), no checkout of PR code (M — the
classic `pull_request_target` pwn does not apply). `fetch-metadata@v3.1.0`
refuses a PR whose author is not Dependabot (`src/dependabot/verified_commits.ts:27`),
whose first commit's author is not Dependabot (`:38-45`) or whose first commit
is unverified (`:48-52`), and then fails the step (`src/main.ts:44`, `:47`), so
the next step (`if:` without `always()`) is skipped: fail closed (M at the pin).
Residuals: only `commits[0]` is checked, the gate relies on `github.actor`
(ha2fabric's HR-P3-sup-47 added `github.event.pull_request.user.login`), and
**every** non-major update is merged, including `github-actions` group updates
(M: #26, #25, #22, #20, #16, #10, #7, #4 merged by `app/github-actions`). Those
actions run in the three PAT-bearing workflows. Cooldown 7 days
(`dependabot.yml:31-32`). → **CR-P0-sup-25**, **CR-P0-sup-26**.

### 5.5 `ci.yml`, `codeql.yml`

Top-level `contents: read` (`ci.yml:15-16`), `security-events: write` for
CodeQL (`codeql.yml:15-17`); checkouts persist the read token (default; hygiene
only). All `uses:` are SHA-pinned with matching version comments (M, §1), but
the repository does not enforce it (`sha_pinning_required: false`). Tools in CI
pinned (`ci.yml:41`, `:50`). The codegen-staleness check (`ci.yml:52-62`)
protects `gen_vocab.go` against `data/`; **nothing checks `data/` against
core** — a hand-edited `data/*.json` passes CI if the tests pass (M). CodeQL
scans Go only (`codeql.yml:36`), not the workflows (`actions`) nor
`extract.py` (`python`). → **CR-P0-sup-32**, **CR-P0-sup-33**, **CR-P0-test-20**.

### 5.6 Data integrity from core to consumer

What the peer controls and what it can make the pipeline emit:

| Peer change | Lands as | Caught by | M/I |
| --- | --- | --- | --- |
| Arbitrary code at `pip install` / import | any file in the tree, the tokens | nothing (5.1.1-3) | I |
| A platform module fails to import | platform missing from `mqtt.json` | `TestEveryPlatformHasASchema` (`hacatalog_test.go:72-110`) | M |
| An enum/feature target fails to import or is renamed | key silently absent (`extract.py:308-319`, `:322-328`; warnings only); `script/gen` skips it with a warning (`script/gen/main.go:151`) → Go type gone → hadiff `major` → **unattended minor-tag release with removed types** | only 4 of 27 enum keys are tested (`hacatalog_test.go:288-291`); features none | M code, I event |
| Unit converters / number relations / light variants / vacuum strings fail | warning, table emptied (`extract.py:367-368`, `:405`, `:444`, `:531`) | partly (`TestDispatchingPlatforms`, `TestSchemaKeyTypesAreUsable` ≥300 typed keys) | M |
| A key's `required` flips, a key or a unit or an `AmbiguousUnits` entry is removed | hadiff `additive` → patch release (`script/hadiff/main.go:9-17`, `:65-92`) | only hand-written spot checks (`TestDeviceBundleSchema`, `TestEnergyAdmitsTotalStateClasses`, `TestAmbiguousUnitsCarryTheMicroSign`) — the 2026.11 stall is one of them biting | M |
| A version string with `"`, `/`, `&` or a newline (`const.MAJOR_VERSION` etc. are Python values; `git describe`) | `sed` stamp into Go (`script/regenerate.sh:60-61`), raw into a `//` comment of `gen_vocab.go` (`script/gen/main.go:131-138`) → Go code | nothing validates the format | M sinks, I exploit |
| Enum values with odd characters | `%q`-quoted literals, identifiers from letters/digits only (`script/gen/main.go:80-105`, `:194`) | safe | M |

Impact on the consumers (M for the pins and gates, I for behaviour):

* 10 modules pin `v0.4.0`. 8 auto-merge workflows exclude `go-ha-catalog`
  explicitly (openccu-loom, go-hamqtt, go-daikin2mqtt, go-homeconnect2mqtt,
  go-keba2mqtt, go-zendure2mqtt, go-mtec2mqtt, go-unifi2mqtt; grep of
  `go-ha-catalog')` in each `dependabot-auto-merge.yml`), go-ha2fabric
  auto-merges only non-family patch updates
  (`go-ha2fabric/.github/workflows/dependabot-auto-merge.yml:21-38`), but
  **go-hamapping auto-merges every non-major update, go-ha-catalog included**
  (`go-hamapping/.github/workflows/dependabot-auto-merge.yml:18-19`). Since the
  module stays v0 and maps removals to a minor bump (`script/next-version.sh:76-86`),
  Dependabot reports such an update as `semver-minor`, so the major gate never
  fires (I, Dependabot semantics). → **CR-P0-sup-36** (upstream to go-hamapping).
* Where a human gate exists it sees `go.mod`/`go.sum` only, not the catalog
  diff; the hadiff report lives in the tag annotation and release body
  (`tag-on-regen-merge.yml:124-128`, `release-on-tag.yml:56-67`).
* A tampered `hacatalog.go`/`gen_vocab.go` (an `init()`) executes in every
  consumer process: openccu-loom, go-ha2fabric, the six bridges (I). A
  tampered table changes what go-hamqtt accepts/emits in discovery configs
  (keys, abbreviations, `AmbiguousUnits`), which Home Assistant discards
  silently on error (CLAUDE.md, "Two traps") (I).
* Once the proxy fetched a tag, the bytes are fixed in the checksum database;
  recovery is `retract` plus a new tag, not removal (I, Go docs).

### 5.7 Local developer path

`make setup` installs `gofumpt@latest` and `golangci-lint@latest`
(`Makefile:150-153`) while CI pins `v0.11.0` and `v2.14.0` (`ci.yml:41`,
`:50`): local and CI gates drift, and `@latest` is fetched unreviewed (M).
`make regenerate` (`Makefile:190-193`) runs `script/regenerate.sh $(HA_CORE)`,
default `../core` (`Makefile:144`) — a sibling **working tree**, not a
verified tag — and therefore the whole 5.1.1 code path (pip install, import of
HA) on the owner's machine with the owner's credentials (A6). The venv is
reused across runs (`script/regenerate.sh:33-36`), so one poisoned install
persists. `PYTHON` and `HA_CATALOG_VENV` come from the environment
(`:24-25`). → **CR-P0-sup-34**, **CR-P0-sup-35**.

### 5.8 Docs about the gate

`CLAUDE.md:86-89` and `README.md:65-66` say a removed constant "bumps the
major" and that the consumers' non-major auto-merge "is where the review gate
belongs"; `script/next-version.sh:76-86` maps a removal to a minor bump, and the
real gate is the consumers' explicit exclusion (5.6). `CLAUDE.md:26` and
`hacatalog.go:11` say "six consumers"; there are ten (M). → **CR-P0-doc-20**.

## 6 Findings

Severity: high / medium / low / note. "Hold" = a security item that stays in
`held/` until its fix merges.

| ID | Sev. | File:line | Claim | M/I | Hold |
| --- | --- | --- | --- | --- | --- |
| CR-P0-sup-20 | **high** | `regenerate-on-ha-release.yml:56-60`, `:90-97`, `:118-120`; `script/regenerate.sh:39-45`; `script/extract.py:39` | `RELEASE_PAT` (owner account) and the write `GITHUB_TOKEN` are on disk while core's code and ≈ 40+ PyPI packages run in the same job | M (co-location), I (exploit) | yes |
| CR-P0-sup-21 | **high** | `regenerate-on-ha-release.yml:129`, `:144`, `:177`, `:184`, `:219-220`; `tag-on-regen-merge.yml:36-39`, `:128-129`; branch protection (0 approvals) | No human and no path allow-list between core's source and a published tag; the job commits whatever the untrusted step changed (`git add -A`), including Go code, and every check runs that tree | M | yes |
| CR-P0-sup-22 | medium | `regenerate-on-ha-release.yml:74`, `:95`; `script/extract.py:542-555`; `hacatalog.go:38` | Core is checked out and recorded by mutable tag name; no commit SHA pinned or recorded; core tags are lightweight, unprotected, releases not immutable | M | yes |
| CR-P0-sup-24 | medium | `regenerate-on-ha-release.yml:99-104`; `tag-on-regen-merge.yml:55-59`; `release-on-tag.yml:36-40` | The job that runs untrusted code writes the main-scoped Go build cache that the PAT-bearing tag job and the release job restore | M (cache scope, keys), I (poisoning) | yes |
| CR-P0-sup-25 | medium | `dependabot-auto-merge.yml:18-20`; `dependabot.yml:27-42` | Action SHA updates for workflows that hold `RELEASE_PAT` are merged without review | M | yes |
| CR-P0-sup-27 | medium | repo settings | No tag ruleset, immutable releases off, `enforce_admins: false`: the owner's PAT (or a leak of it) can move/delete `v*` tags and push to `main` past the required checks | M settings, I bypass by token | yes |
| CR-P0-sup-29 | medium | `regenerate-on-ha-release.yml` (no failure path); `README.md:15-16` | Regeneration has failed daily for 24 days (since 2026-11-05) with no issue or signal; catalog `2026.10.4` vs HA `2026.11.3` | M | no |
| CR-P0-sup-36 | medium | `go-hamapping/.github/workflows/dependabot-auto-merge.yml:18-19` | go-hamapping auto-merges go-ha-catalog bumps; v0 minor carries removals | M | no (status: upstream, go-hamapping review) |
| CR-P0-gen-20 | medium | `script/extract.py:308-328`, `:367`, `:405`, `:444`, `:477-479`, `:531`; `script/gen/main.go:151`; `hacatalog_test.go:288-291` | Extraction failures are warnings; a dropped vocabulary becomes an unattended "removal" release | M code, I event | no |
| CR-P0-sup-23 | low | `regenerate-on-ha-release.yml:24-28`, `:66-70`, `:83` | Dispatch `tag` is unvalidated: a branch, `refs/pull/N/head` or a fork-network SHA is regenerated, auto-merged and tagged as if a release; `force` interpolated inline | M | yes (until fixed with sup-22) |
| CR-P0-sup-26 | low | `dependabot-auto-merge.yml:12`, `:17` | Gate on `github.actor` only; fetch-metadata checks only `commits[0]`; no version comment | M | no |
| CR-P0-sup-28 | low | secret `RELEASE_PAT` | The PAT is the owner's personal token; type, scope, expiry unknown; blast radius possibly every owner repository | M owner, I scope | yes |
| CR-P0-sup-30 | low | `tag-on-regen-merge.yml:36-39` | Any merged same-repo PR from a `regen/` branch is tagged; no author/path check | M | no |
| CR-P0-sup-31 | low | `release-on-tag.yml:9-12`; `script/next-version.sh:91-115` | Any tag name releases; next version taken from an unvalidated tag list (only MAJOR checked) | M, I (rc arithmetic) | no |
| CR-P0-sup-32 | low | `ci.yml:30`, `:72`; `codeql.yml:28`; `release-on-tag.yml:29-34`; `tag-on-regen-merge.yml:46-53`; repo `sha_pinning_required: false` | No `persist-credentials: false`; SHA pinning not enforced at repository level | M | no |
| CR-P0-sup-33 | low | `codeql.yml:36` | CodeQL scans Go only; workflows and `extract.py` unscanned | M | no |
| CR-P0-sup-34 | low | `Makefile:150-153` vs `ci.yml:41`, `:50` | `make setup` installs tools `@latest`; CI pins | M | no |
| CR-P0-sup-35 | low | `Makefile:144`, `:190-193`; `script/regenerate.sh:24-41` | `make regenerate` runs core's code and PyPI installs on the developer machine with full credentials, from a working tree, unpinned pip, sdists allowed, reused venv | M | no |
| CR-P0-gen-21 | low | `script/regenerate.sh:52-61`; `script/gen/main.go:131-138`; `script/extract.py:544` | Snapshot version/ref unvalidated before entering Go source (`sed` stamp, comment line) | M sinks, I exploit | yes (becomes the boundary after sup-20's split) |
| CR-P0-gen-22 | low | `script/hadiff/main.go:9-17`, `:65-92` | Removal of data-only facts (keys, `required` flips, units, `AmbiguousUnits`) is "additive" → unattended patch release | M | no |
| CR-P0-test-20 | low | `ci.yml:52-62` | `data/` has no provenance check; a hand-edited table passes CI | M | no |
| CR-P0-doc-20 | low | `CLAUDE.md:26`, `:86-89`; `README.md:65-66`; `hacatalog.go:11` | Docs misstate the release gate (removal → "major") and the consumer count ("six", measured ten) | M | no |

Unused numbers in 20-49 are free for phase 0's evidence reviewer.

## 7 Per finding: attack path and proposed fix

### CR-P0-sup-20 — high — tokens on disk while third-party code runs

**Attack path.** A malicious release of any PyPI package HA pins (or of a
transitive dependency allowed by `package_constraints.txt`), or a malicious
commit in core at a release tag, runs during `pip install` or `import
homeassistant` → reads `$RUNNER_TEMP/git-credentials-*.config` (or `git config`
in the workspace) → exfiltrates `RELEASE_PAT` (owner account, scope unknown,
sup-28) and the write `GITHUB_TOKEN` → pushes to any branch, tags, opens and
merges PRs, and — if the PAT is classic — does the same in every repository of
the owner.

**Fix (workflow, coordinating session only per CLAUDE.md).** Split into two
jobs:
1. `extract` — `permissions: { contents: read }`, no secrets, both checkouts
   with `persist-credentials: false`, `setup-go`/`setup-python` with caching
   off, core checked out by commit SHA (sup-22). Runs `regenerate.sh`, then
   uploads **only** `data/*.json` as an artifact.
2. `publish` — fresh runner, `needs: extract`, the PAT (ideally from an
   environment, see sup-27/28), checks out `main`, downloads the artifact into
   `data/`, rejects any file outside the known nine names, validates
   `snapshot.json` (gen-21), runs `script/gen` and the stamp from `main`'s
   trusted code, `go test`, hadiff, commits **only** `data/`, `gen_vocab.go`,
   `hacatalog.go` (fail if `git status --porcelain` lists anything else),
   pushes, opens the PR.
Optional hardening: `pip install --only-binary=:all:` (sup-35) and an egress
allow-list on the extract job.

### CR-P0-sup-21 — high — no review between core and a tag

**Attack path.** As sup-20, but the payload stays in the tree instead of
stealing: it edits `hacatalog.go` to add an `init()`, or `script/hadiff` to say
`none`, or a test to pass; `git add -A` commits it, CI passes on the
attacker's tree, auto-merge merges, the tag job tags, consumers lifting the
version run it. Without code execution, a wrong-but-plausible table (gen-20,
gen-22) takes the same unreviewed path.

**Fix.** (a) The path allow-list of sup-20's `publish` job. (b) A human gate
before the **tag** (the merge of a stamp-only PR can stay automatic): put the
tag job behind an environment with a required reviewer. Because the tag job
runs on `pull_request: closed` (ref `refs/pull/N/merge`), the environment
cannot use a "protected branches only" policy; either no branch policy plus a
reviewer, or move the tag job to `push: branches: [main]` with a regen-commit
detector. Settings (not run):

```sh
gh api -X PUT repos/SukramJ/go-ha-catalog/environments/release \
  --input - <<'EOF'
{"reviewers":[{"type":"User","id":5650106}],
 "prevent_self_review":false,
 "deployment_branch_policy":null}
EOF
```

then `environment: release` on `tag-on-regen-merge.yml`'s job and the PAT moved
into that environment (sup-28). Alternative (owner choice): require a review on
regen PRs whose verdict is not `none` — only workable if the PAT belongs to a
bot account or an App, since the owner cannot approve a PR authored by his own
account.

### CR-P0-sup-22 — medium — core pinned by mutable tag name

**Attack path.** Someone with tag rights in core (or a compromised maintainer)
moves `2026.x.y` to another commit after release; the daily poll extracts the
moved tag; the catalog records only the name, so the substitution is invisible
afterwards and irreproducible.

**Fix.** Resolve `TAG → SHA` with `gh api repos/home-assistant/core/git/ref/tags/$TAG`
(dereference an annotated tag), check out `ref: <sha>`, assert `git rev-parse
HEAD` equals it, record the SHA in `data/snapshot.json` (new field `commit`)
and in the PR body; optionally compare with the release's `target_commitish`
resolution at publish time.

### CR-P0-sup-23 — low — unvalidated dispatch `tag`

**Path.** The owner (or a hijacked session) dispatches with `dev`,
`refs/pull/12345/head` or a SHA → the extract runs a fork's code (sup-20
applies with an attacker who needs no HA rights) and the result is auto-merged
and tagged as a release.

**Fix.** In the resolve step: `[[ $TAG =~ ^[0-9]{4}\.[0-9]{1,2}\.[0-9]+$ ]]`
and `gh api repos/home-assistant/core/releases/tags/$TAG --jq .prerelease` must
be `false`; then sup-22's SHA pin. Move `force` into `env:` (`FORCE: ${{
inputs.force }}`).

### CR-P0-sup-24 — medium — cache poisoning into the PAT job

**Path.** Untrusted code in `extract` writes a Go build-cache entry for
`script/hadiff` (or a stdlib package) under the main-scoped key; the next
tag job restores it, builds `hadiff` from the poisoned cache and runs it with
the PAT persisted in `.git/config`.

**Fix.** `cache: false` on `setup-go` in `regenerate-on-ha-release.yml`,
`tag-on-regen-merge.yml` and `release-on-tag.yml` (the module has no
dependencies; the cache saves seconds). Keep it only in `ci.yml`/`codeql.yml`.

### CR-P0-sup-25 — medium — unreviewed action updates into PAT workflows

**Path.** A compromised action release (new commit under a new tag) is picked
by Dependabot after the 7-day cooldown, auto-merged, and runs in
`regenerate`/`tag` with the PAT.

**Fix.** Auto-merge only `gomod` patch updates (there are none: no `require`
block), never `github-actions`; or exclude the actions that run beside the
PAT. Same gate as go-ha2fabric (`user.login` + patch only).

### CR-P0-sup-26 — low — auto-merge gate on `github.actor`

**Fix.** `if: github.event.pull_request.user.login == 'dependabot[bot]' &&
github.actor == 'dependabot[bot]'`; add `# v3.1.0` to the `uses:` line.

### CR-P0-sup-27 — medium — tags and main not protected against the token

**Path.** A leaked PAT (sup-20) or a mistake moves or deletes `v0.4.0` before
the proxy cached it, or pushes straight to `main` (admin bypass).

**Fix (not run).**

```sh
# v* tags: no update, no deletion (creation stays with the PAT/owner)
gh api -X POST repos/SukramJ/go-ha-catalog/rulesets --input - <<'EOF'
{"name":"release tags","target":"tag","enforcement":"active",
 "conditions":{"ref_name":{"include":["refs/tags/v*"],"exclude":[]}},
 "rules":[{"type":"update"},{"type":"deletion"},{"type":"non_fast_forward"}],
 "bypass_actors":[]}
EOF
# immutable releases (assets and tag of a published release fixed)
gh api -X PUT repos/SukramJ/go-ha-catalog/immutable-releases
# admins (the owner and his PAT) bound by the required checks too
gh api -X POST repos/SukramJ/go-ha-catalog/branches/main/protection/enforce_admins
# enforce SHA pinning of actions
gh api -X PUT repos/SukramJ/go-ha-catalog/actions/permissions \
  -F enabled=true -f allowed_actions=all -F sha_pinning_required=true
```

### CR-P0-sup-28 — low — the PAT is the owner's personal token

**Fix.** Owner replaces it with a fine-grained token: resource owner
`SukramJ`, only `go-ha-catalog`, Contents RW, Pull requests RW, no Workflows,
expiry ≤ 90 days; or a GitHub App installation token (`actions/create-github-app-token`)
which also makes owner review of regen PRs possible (sup-21). Store it in the
environment, then remove the repo-level secret (not run):

```sh
gh secret set RELEASE_PAT --repo SukramJ/go-ha-catalog --env release   # value typed by the owner
gh api -X DELETE repos/SukramJ/go-ha-catalog/actions/secrets/RELEASE_PAT
```

### CR-P0-sup-29 — medium — 24 days of silent failure

**Fix.** A final step `if: failure()` in the regeneration workflow that opens
or updates one issue (`issues: write`, `GITHUB_TOKEN`, in the privileged job
only, never in `extract`) naming the HA tag and the failing step; README's
"automatic" sentence states that a failing guard stops the pipeline until a
human acts. The 2026.11 device-bundle change itself is phase 1 G's question
(is `components` optional upstream at `2026.11.3`; is the test or the data
wrong).

### CR-P0-sup-30 — low — tag job trusts the branch prefix

**Fix.** Additionally require `github.event.pull_request.head.repo.full_name
== github.repository` and `github.event.pull_request.user.login ==
'<PAT or App login>'`, and fail if the merged diff touches anything outside
`data/`, `gen_vocab.go`, `hacatalog.go`.

### CR-P0-sup-31 — low — any tag releases; tag list unvalidated

**Fix.** `on.push.tags: ['v[0-9]+.[0-9]+.[0-9]+']`; in `next-version.sh` take
the highest tag matching `^v0\.[0-9]+\.[0-9]+$` and validate `MINOR`/`PATCH`
as numeric.

### CR-P0-sup-32 — low — credential persistence, SHA pinning not enforced

**Fix.** `persist-credentials: false` on every checkout that does not push
(`ci.yml`, `codeql.yml`, `release-on-tag.yml`); the SHA-pinning setting is in
sup-27.

### CR-P0-sup-33 — low — CodeQL language coverage

**Fix.** `languages: go, actions, python` (matrix, `build-mode: none` for
`actions` and `python`).

### CR-P0-sup-34 — low — `@latest` tools

**Fix.** `GOFUMPT_VERSION ?= v0.11.0`, `GOLANGCI_LINT_VERSION ?= v2.14.0` in the
Makefile, used by `setup` and, through `make`, by `ci.yml` (one source).

### CR-P0-sup-35 — low — local regeneration runs untrusted code

**Fix.** Document `make regenerate` as CI-only or container-only (e.g. a
`regenerate-container` target running `script/regenerate.sh` in
`python:<ha version>` with only the two directories mounted and no
credentials), take `HA_CORE` as a `git worktree` at the verified SHA, pin
`pip` and add `--only-binary=:all:` where the wheels exist (I, to be tried),
fail instead of falling back to `paho-mqtt 2.1.0` (`script/regenerate.sh:31`).

### CR-P0-sup-36 — medium — go-hamapping auto-merges catalog bumps

**Fix (in go-hamapping, its review).** The go-ha2fabric gate, or the
`!contains(…, 'go-ha-catalog')` exclusion the other eight carry.

### CR-P0-gen-20 — medium — extraction failures become releases

**Path.** A native library missing on the runner (the 2026-11-28 log shows
`RuntimeError: Unable to locate turbojpeg library` during import, harmless
that day) or an upstream rename makes one `_resolve()` fail → the vocabulary
vanishes → hadiff `major` → tag `v0.(n+1).0` without that Go type, unreviewed.

**Fix.** The extractor counts its `!` paths and exits non-zero unless the key
is on an explicit allow-list in the repository; `script/gen` fails instead of
warning (`main.go:151`); a test asserts every `ENUM_TARGETS`/`FEATURE_TARGETS`
key is present in `enums.json`/`features.json`; a hadiff `major` verdict never
tags without the owner (sup-21).

### CR-P0-gen-21 — low — snapshot version reaches Go source unvalidated

**Fix.** In `extract.py` assert `version` matches
`^[0-9]{4}\.[0-9]{1,2}\.[0-9]+$` and `ref` matches `^[0-9A-Za-z._-]+$`; repeat
the check in `regenerate.sh` before `sed`, and in `script/gen` before
formatting the header (or `%q` it into a string constant). Required once
sup-20 makes `data/` the boundary.

### CR-P0-gen-22 — low — data-only removals released as patch

**Fix (owner choice).** Either hadiff reports removals in tables (keys,
`required` flips, units, abbreviations, `AmbiguousUnits`) as their own verdict
that needs the owner, or the release notes list them and the docs say so.

### CR-P0-test-20 — low — `data/` has no provenance check

**Fix.** A weekly unprivileged workflow (the sup-20 `extract` job alone, at
`snapshot.json`'s recorded commit) that regenerates and fails on any diff
against `main`'s `data/` — also the phase-0 "reproduces byte for byte"
evidence in CI.

### CR-P0-doc-20 — low — docs misstate the gate and the consumer count

**Fix.** CLAUDE.md and README: in v0 a removal is a **minor** bump
(`next-version.sh`), the gate is each consumer's explicit exclusion of
go-ha-catalog from auto-merge (and the tag gate of sup-21 once it exists);
"ten consumers" or no number.

## 8 Open questions for the owner (wizard candidates, recommendation first)

1. **Gate before a release** (sup-21, gen-20, gen-22): (a) *recommended* —
   regen PRs keep auto-merging, the **tag** waits for the owner's approval in
   an environment `release`; (b) every regen PR with a verdict other than
   `none` needs the owner's review (requires a bot/App identity, Q2);
   (c) leave unattended, add only the path allow-list.
2. **Identity of the automation** (sup-28): (a) *recommended* — a GitHub App
   installed on this repository only (short-lived tokens, owner can review its
   PRs); (b) a fine-grained PAT scoped to this repository, no Workflows
   permission, ≤ 90 days; (c) keep the current PAT. Please also state the
   current PAT's type and scope (not readable by `gh api`).
3. **Split the regeneration job** (sup-20, sup-24): (a) *recommended* —
   unprivileged extract job + privileged publish job with path allow-list,
   caches off; (b) keep one job, only `persist-credentials: false` and the
   PAT fetched just before the push (still exposed to the VM, weaker).
4. **Repository settings** (sup-27): (a) *recommended* — run all four calls
   (tag ruleset, immutable releases, `enforce_admins`, SHA pinning);
   (b) tag ruleset and immutable releases only; (c) none.
5. **Dependabot auto-merge here** (sup-25, sup-26): (a) *recommended* — the
   go-ha2fabric gate (author check, patch only, never `github-actions`);
   (b) keep `github-actions` auto-merge with the author check.
6. **Local `make regenerate`** (sup-35): (a) *recommended* — container-only
   target, the bare target documented as CI-only; (b) keep, document the risk.
7. **The stalled 2026.11 regeneration** (sup-29): (a) *recommended* — leave it
   stalled until phase 1 G has judged `components` at `2026.11.3`; (b) relax
   the test now so the pipeline catches up (it would release unattended under
   today's pipeline).
