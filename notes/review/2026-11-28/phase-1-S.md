# Phase 1 S — the pipeline (go-ha-catalog)

- **Code:** HEAD `91c578b` (branch `review/p1` = origin/main after phase 0,
  #31 "classify without the environment"); worktree clean before and after.
- **Date:** 2026-11-29.
- **Scope (full cut):** `.github/workflows/*` (7), `.github/dependabot.yml`,
  `script/regenerate.sh`, `script/next-version.sh`, `script/stamp.sh` (called
  by both), `script/extract.py` (what it executes, imports and touches, not
  what it extracts), `Makefile`, `.golangci.yaml`; repository settings by
  read-only `gh api` GETs (repo, rulesets, `main` protection, environments
  `regen`/`release` with protection rules and branch policies, secret and
  variable names, Actions permissions, fork-PR approval, immutable releases,
  vulnerability alerts, secret scanning / push protection, caches, runs).
- **Not run:** actionlint (not installed; running it via `go run` was refused
  by the session's permission classifier), zizmor (not installed). The
  `${{ }}`-in-`run:` sweep was done by script over every workflow: **no hit**.
  No `make check`, no repo-wide lint (CLAUDE.md).
- **Settings measured (2026-11-29):** `RELEASE_PAT` deleted (no repo
  secret); `REGEN_APP_PRIVATE_KEY` in env `regen` (`protected_branches`) and
  `release` (owner required reviewer, no branch policy, `can_admins_bypass`);
  tag ruleset `v*` with `update`/`deletion`/`non_fast_forward`, no bypass;
  `main`: 8 required checks pinned to app 15368, `strict`, 0 approvals,
  `enforce_admins`; `sha_pinning_required: true`, `allowed_actions: all`,
  default token read; immutable releases on; Dependabot alerts and security
  updates on; secret scanning and push protection on.
- **Phase 0 settled, not re-reported:** sup-20, -21 (decision 11), -22 to -28,
  -30 to -34, gen-07/-20/-22, test-20. No regression found in those fixes;
  the residuals below name the old ID where one applies.

Severity, then status (all open), `file:line`, claim with **M:** measured and
**I:** inferred apart, reference, proposed fix.

| ID | sev | status | finding |
| --- | --- | --- | --- |
| (held) CR-P1-sup-01 | medium | open | held |
| (held) CR-P1-sup-02 | medium | open | held |
| (held) CR-P1-sup-03 | low | open | held |
| CR-P1-sup-20 | low | open | **The gofumpt pin lives in two places again, and `make regenerate` reformats with whatever `gofumpt` is on `PATH`.** **Where:** `script/stamp.sh:17` (`go run mvdan.cc/gofumpt@v0.11.0`), `Makefile:24` (`GOFUMPT_VERSION ?= v0.11.0`), `Makefile:98` (`$(GOFUMPT) -w` = the bare binary), `Makefile:22-23` (comment: "the same pins as the lint job in ci.yml. Bump both together" — CI now runs `make setup`, `ci.yml:40-44`). **M:** the lines. **I:** a Makefile bump without `stamp.sh` makes the publish job format with the old gofumpt while `ci.yml`'s codegen check (`:55-65`) uses the new one; a formatting difference fails the required `lint` check on every regeneration PR and the pipeline stalls. **Ref:** CR-P0-sup-34 ("one pin in the Makefile, CI uses it"). **Fix:** `stamp.sh` takes `GOFUMPT` from its caller only (`${GOFUMPT:?}`), the Makefile passes `GOFUMPT="$(GO) run mvdan.cc/gofumpt@$(GOFUMPT_VERSION)"` to `regenerate.sh`/`stamp.sh`, the publish job calls `make stamp` (new target) instead of the script; drop `Makefile:98`'s second format; correct `:22-23`. Guard: a CI step that greps every `gofumpt@` in the tree and fails on more than one version. |
| CR-P1-sup-21 | low | open | **Only the regeneration workflow reports a failure; the tag workflow and the weekly provenance check fail silently.** **Where:** `tag-on-regen-merge.yml` (no failure job; refusals at `:79-87`, `:150-153`, `jq -e` at `:110`, the `release` approval expiring after 30 days), `reproduce.yml` (no failure job). **M:** `regenerate-on-ha-release.yml:331-355` is the only `report-failure`. **I:** GitHub's default notification mails the actor of the last cron edit for a scheduled run, but a `pull_request`-triggered tag run that refuses (paths, author) reaches nobody; a merged regeneration then stays untagged. Same defect class as CR-P0-sup-01. **Fix:** the same `report-failure` job (`issues: write`, one issue per workflow title) in both; for the tag workflow also on `cancelled()`. |
| CR-P1-sup-22 | low | open | **`release-on-tag.yml` runs a third-party action and the tagged tree's tests with a `contents: write` token.** **Where:** `release-on-tag.yml:15-16` (workflow-level `contents: write`), `:44-45` (`go test ./...`), `:72-82` (`softprops/action-gh-release@8a0cd65… # v3` with `GITHUB_TOKEN`; the comment names no exact version). **M:** the lines. **I:** the write token can create, not move, `v*` tags (ruleset has no `creation` rule) and edit releases; the third-party action is SHA-pinned and its updates are reviewed (decision 9), so this is reduction of surface, not an open path. **Fix:** a `verify` job with `contents: read` (checkout, `go test`, compose the body, upload it) and a `release` job with `contents: write` that runs only `gh release create "$GITHUB_REF_NAME" --verify-tag --title "$GITHUB_REF_NAME" --notes-file RELEASE_BODY.md --generate-notes` — no third-party action left in the repository's write paths. |
| CR-P1-sup-23 | low | open | **Any action from any owner may run; only SHA pinning is enforced.** **Where:** settings `actions/permissions` `allowed_actions: "all"`. **M:** `gh api repos/SukramJ/go-ha-catalog/actions/permissions` → `{"allowed_actions":"all","sha_pinning_required":true}`. **I:** the workflows use `actions/*`, `github/codeql-action/*`, `dependabot/fetch-metadata`, `softprops/action-gh-release`; an allow-list turns a future careless `uses:` into a hard failure. **Fix (owner, settings):** `gh api -X PUT …/actions/permissions -F enabled=true -f allowed_actions=selected -F sha_pinning_required=true`, then `-X PUT …/actions/permissions/selected-actions` with `github_owned_allowed: true`, `verified_allowed: false`, `patterns_allowed: ["dependabot/fetch-metadata@*", "softprops/action-gh-release@*"]` (the last dropped with sup-22's fix). |
| CR-P1-sup-24 | note | open | **Secret scanning does not look for generic private keys.** **Where:** `security_and_analysis.secret_scanning_non_provider_patterns: disabled`, `secret_scanning_validity_checks: disabled`. **M:** `gh api repos/SukramJ/go-ha-catalog`. **I:** the App's PEM private key is not a provider token with a registered pattern; the non-provider set includes RSA/OpenSSH private keys, so a key pasted into an issue or committed by mistake is only found with it on. **Fix (owner):** `gh api -X PATCH repos/SukramJ/go-ha-catalog --input -` with `{"security_and_analysis":{"secret_scanning_non_provider_patterns":{"status":"enabled"}}}`. |
| CR-P1-sup-25 | note | open | **`dependabot.yml` still sets `reviewers`.** **Where:** `.github/dependabot.yml:12-13`, `:33-34`. **M:** the lines. **I:** GitHub retired the `reviewers` option in favour of CODEOWNERS (2025); it is ignored or warned about, so nobody is asked by it. **Fix:** remove both blocks; if a review request is wanted, `.github/CODEOWNERS` with `.github/ @SukramJ` (owner's call, see held sup-01 (d)). |
| CR-P1-sup-26 | note | open | **Fork pull requests from returning contributors run CI without approval.** **Where:** `actions/permissions/fork-pr-contributor-approval` = `first_time_contributors`. **M:** the GET. **I:** fork runs get a read token and PR-scoped caches only; with no outside contributors, `all_external_contributors` costs nothing and removes the question. **Fix (owner):** `gh api -X PUT …/actions/permissions/fork-pr-contributor-approval -f approval_policy=all_external_contributors`. |
| CR-P1-sup-27 | note | open | **The publish job checks `snapshot.json`'s version and commit but not its `ref` or its key set.** **Where:** `regenerate-on-ha-release.yml:215-222`. **M:** only `.version` and `.commit` compared; `script/stamp.sh:30` checks `ref` against a pattern only. **I:** core is checked out at the tag's commit, so `git describe --tags` must print exactly the tag; a `ref` of another release (`2026.11.0b3`) or extra keys would pass and land in `SnapshotRef` / the embedded file. Cosmetic today; the check is one line. **Fix:** `test "$(jq -r .ref data/snapshot.json)" = "$UPSTREAM"` and `jq -e 'keys == ["commit","ref","version"]' data/snapshot.json`. |
| CR-P1-sup-28 | low | open | **CR-P0-sup-35's container target, designed (no code).** See "Design: `make regenerate-container`" below. **M:** `Makefile:20` (`HA_CORE ?= ../core`, a sibling working tree), `Makefile:94-99`, `script/regenerate.sh:30`, `:43-51` (venv in the repository, `pip install` of core's requirements with the caller's rights). **Ref:** threat model §7 sup-35; register row sup-35 ("a container target → phase 1 S"). |
| CR-P1-gen-20 | low | open | **The local venv is reused across Home Assistant versions, so a local extraction does not run in the environment CI runs in.** **Where:** `script/regenerate.sh:30` (`.venv` in the repository root), `:43-51` (create only if missing, then `pip install` on top). **M:** the lines; CI's extract and reproduce jobs start from a fresh runner. **I:** packages dropped from core's `requirements.txt` stay installed; the probatio trap (`script/extract.py:22-28`) depends on which `voluptuous` is importable, so a stale real `voluptuous` or another leftover can change what the extractor reads with no error — `make regenerate` and `reproduce.yml` can then disagree on the same core commit. **Fix:** key the venv by core commit (`.venv/<sha12>`, or a container volume as in the design below) and print `pip freeze` into the run log; or recreate the venv on every run (slower). |
| CR-P1-doc-20 | low | open | **`CLAUDE.md` hands `make regenerate HA_CORE=../core` to a Sonnet agent, which the same file says to run only in a throwaway environment.** **Where:** `CLAUDE.md:191` (model table, "Work a test or generator checks immediately") vs `CLAUDE.md:162-164`, `README.md:96-98`, `script/regenerate.sh:11-14`. **M:** the lines. **I:** an agent following the table runs core's code and PyPI installs on the owner's box with his credentials (git, `gh`, SSH agent). **Fix:** the row names `make regenerate-container` (sup-28) or "CI only (`reproduce.yml` dispatch)"; `CLAUDE.md:12` and `README.md:91` likewise. |
| CR-P1-doc-21 | note | open | **The publish step's comment says a new table is allowed; the tests forbid one.** **Where:** `regenerate-on-ha-release.yml:201-202`, `CLAUDE.md:126` ("flat, plainly named `*.json`") vs `hacatalog_test.go:51` (ReadDir must list exactly 9 entries) and `script/extract.py:627-637` (a fixed nine names). **M:** the lines. **I:** a tenth file fails `go test` in the same job, so nothing gets through; the comment and the open regex (`:209`) only mislead. **Fix:** allow exactly the nine names in `:209` (and in the `git status` / classify allow-lists, `:269-270`, `tag-on-regen-merge.yml:85-86`), correct the comment; adding a table then means changing the list, the test and `extract.py` together. |

## Design: `make regenerate-container` (CR-P1-sup-28, from CR-P0-sup-35)

Goal: a local regeneration that runs Home Assistant's code and PyPI packages
with nothing of the developer's to steal or change, reproducing `data/` byte
for byte like `reproduce.yml`. Split as in the workflow: the untrusted half in
a container, the trusted half (`stamp.sh`, tests) on the host.

1. **Host, trusted — resolve and fetch.** `TAG` (default: `SnapshotVersion`)
   validated `^[0-9]{4}\.[0-9]{1,2}\.[0-9]+$`; `SHA` from
   `git ls-remote https://github.com/home-assistant/core "refs/tags/$TAG^{}"`
   (or the `gh api` dereference of the workflow); a fresh, self-contained
   clone in a temp dir: `git init`, `git fetch --depth 1 origin "refs/tags/$TAG:refs/tags/$TAG"`,
   `git checkout "$SHA"`, assert `rev-parse HEAD = SHA` — never `../core`, never
   a `git worktree` (its `.git` points into the host repository). `.python-version`
   read and validated `^[0-9]+\.[0-9]+(\.[0-9]+)?$`.
2. **Image.** `script/Containerfile.regen`: `FROM python:<ver>-slim@sha256:<digest>`
   (digest pinned; Dependabot `docker` ecosystem on `/script` keeps it current),
   `apt-get install --no-install-recommends git` (`extract.py:566-602` runs
   `git describe`/`rev-parse`). No repository content baked in.
3. **Run A — install (network on).** `podman run --rm --user "$(id -u):$(id -g)"
   --read-only --tmpfs /tmp -e HOME=/tmp --cap-drop=ALL --security-opt
   no-new-privileges -v "$CORE:/core:ro" -v "ha-catalog-venv-<sha12>:/venv"`
   → `python -m venv /venv && /venv/bin/pip install -r /core/requirements.txt
   "paho-mqtt==$PAHO"` (`$PAHO` read on the host as `regenerate.sh:36-41` does).
   The venv volume is keyed by core commit (fixes CR-P1-gen-20).
4. **Run B — extract (`--network=none`).** Same hardening; mounts: core `:ro`,
   venv volume `:ro`, `script/extract.py` alone `:ro` at `/x/extract.py`, an
   empty host temp dir at `/out` (the only writable mount); command
   `env PYTHONPATH=/core /venv/bin/python /x/extract.py --core /core --out /out`.
   No `$HOME`, no SSH agent, no docker/podman socket, no `--env-host`, no
   mount of the repository (so no `.git`, hooks, `script/`, `Makefile`).
   Rootless podman preferred; docker works with the same flags.
5. **Host, trusted — take and stamp.** The publish job's checks verbatim: only
   the nine names, regular files, no nesting; `snapshot.json` version = `TAG`,
   commit = `SHA`, ref = `TAG` (sup-27); then copy into `data/`,
   `make stamp` (sup-20), `make test`. A shared script
   (`script/take-data.sh <dir> <tag> <sha>`) serves both the workflow and the
   target, so the checks cannot drift.
6. **`make regenerate`** keeps working for throwaway VMs but refuses unless
   `ALLOW_HOST_REGEN=1` is set, printing the container target instead.
7. **Acceptance.** `make regenerate-container TAG=2026.10.4` leaves
   `git status --porcelain` empty (the phase-0 extraction equality, now in a
   container); `CLAUDE.md`'s model table and `README.md` name the new target
   (CR-P1-doc-20).

Cost (estimate): run A as slow as today's first venv build (about five
minutes, phase-0 evidence: 325 s), later runs at the same core commit reuse
the volume.

## Checked and found sound (no finding)

- No `${{ }}` inside any `run:` block; every dispatch input, PR field and step
  output reaches a script through `env:` (`regenerate-on-ha-release.yml:72-75`,
  `tag-on-regen-merge.yml:71-72`, `:146-148`, `dependabot-auto-merge.yml:43-46`).
- `GITHUB_OUTPUT`/`GITHUB_ENV` writes carry validated or trusted values
  (`regenerate-on-ha-release.yml:85-112`, `:241`; `tag-on-regen-merge.yml:88`,
  `:110`; `release-on-tag.yml:47-53` reads single lines from a tree whose stamp
  `script/gen` and `TestSnapshotStampsAreWellFormed` validate).
- `extract` holds no secret, `contents: read`, no persisted credentials, no
  cache; its job outputs come from the resolve step, which runs before any
  third-party code; the artifact is the only channel to `publish`, which
  checks names, types, nesting and the snapshot.
- `script/extract.py` executes `import homeassistant` and `__import__` of the
  listed core modules (`:39`, `:319-321`), reads core's generated JSON, runs
  only `git rev-parse`/`describe` in core (`:566-602`, list argv, no shell) and
  writes nine fixed names under `--out` (`:604-637`); it reads no environment
  variable. Data from it reaches Go source only through `script/gen`
  (`%q` values, `vocab.Ident` names; phase-0 fuzz) and the validated stamp.
- `pull_request_target` (`dependabot-auto-merge.yml:12`) checks out nothing;
  gate on PR author and actor; github-actions updates and family modules
  never auto-merge (decision 9).
- Dispatch `tag` validated (CalVer, release not prerelease, resolved to a
  40-hex commit, checkout asserted) — CR-P0-sup-23 holds.
- Every `uses:` pinned by 40-hex SHA with a version comment; repository
  enforces it.
- `next-version.sh` reads only plain `v0.N.N` tags; `release-on-tag.yml`
  triggers only on `v[0-9]+.[0-9]+.[0-9]+`.
- `.golangci.yaml`: `exclusions.generated: lax` skips `gen_vocab.go`, as
  intended; nothing pipeline-relevant.

## Coverage (read completely)

| File | Lines | |
| --- | --- | --- |
| `.github/workflows/ci.yml` | 115 | read |
| `.github/workflows/codeql.yml` | 58 | read |
| `.github/workflows/dependabot-auto-merge.yml` | 46 | read |
| `.github/workflows/regenerate-on-ha-release.yml` | 355 | read |
| `.github/workflows/release-on-tag.yml` | 82 | read |
| `.github/workflows/reproduce.yml` | 93 | read |
| `.github/workflows/tag-on-regen-merge.yml` | 198 | read |
| `.github/dependabot.yml` | 42 | read |
| `script/regenerate.sh` | 61 | read |
| `script/next-version.sh` | 49 | read |
| `script/stamp.sh` | 45 | read |
| `script/extract.py` | 652 | read |
| `Makefile` | 120 | read |
| `.golangci.yaml` | 111 | read |

Read in part for context: `script/hadiff/main.go` (`:1-80`, `:110-165`,
`:323-370`), `script/gen/main.go` (format calls), `hacatalog_test.go`
(`:15-60`, `:330-362`), `CLAUDE.md` (`:105-195`), `README.md` (`:75-100`).
