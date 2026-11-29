# Phase 2 run 1 — verification (go-ha-catalog, held)

Held: discusses CR-P2-sup-01/-02. Untracked (`held/` in `.git/info/exclude`).
Single verifier (Opus), 2026-11-29, read-only; HEAD `347b877` (review/p2).
Inputs: `notes/review/2026-11-28/phase-2-run1.md`, `held/phase-2-run1-held.md`,
the workflows at HEAD, `gh api` GETs (branch protection, ruleset 28322317,
env `regen`, immutable releases). No `make check`, no repo-wide lint.
Marks: **M** measured (line read at HEAD / `gh api`), **I** inferred,
**U** unverified (GitHub semantics not tested here).

## CR-P2-sup-01 — severity argued

- **Who holds the regen App key (M).** Secret `REGEN_APP_PRIVATE_KEY` of env
  `regen` only (no repo secret); env policy `protected_branches: true`, one
  branch rule; the only job naming it is `push`
  (`regenerate-on-ha-release.yml:263-279`), which runs checkout,
  download-artifact, `find`/`diff`/`cp`, `git`, `gh`. Nothing in `push`
  evaluates artifact content as code (paths fixed, non-regular entries
  refused `:309-312`, report only `cat` into a body file). So "code
  execution in `push`" is not a realistic route; a key **leak** (the owner's
  downloaded `.pem`, GitHub-side) is the key-holder route — low likelihood.
- **What a key holder can do (M + I).** `main` protection: PR required with
  `required_approving_review_count: 0`, `restrictions: null`, 8 checks,
  `enforce_admins` (M). The token can request `contents`/`pull-requests`
  write, so it can open **any** PR and arm auto-merge; with green checks it
  lands. Two paths: (a) a `regen/*` PR whose `hacatalog.go` carries extra
  code → classify admits it (`tag-on-regen-merge.yml:105-107`, whole file);
  (b) a PR from any **other** branch carrying any Go file → classify sets
  `release=false` and exits **quietly** (`:74-80`; the loud failure at
  `:70-73` covers only a commit with no PR). Either way the next legitimate
  regeneration is classified over `data/` only (`:128-143`) and the tag
  message = subject + data report (`:228`). Required `lint` pins
  `gen_vocab.go` to `data/` (`ci.yml:55-65`, M) unless the App can also
  edit workflows (installation permissions not readable by GET, **U**).
- **A second route the run did not name (I/U) — no key needed.** `push`
  takes `hacatalog.go` from the `catalog-tree` artifact of `build`
  (`:242-251` → `:292-295`, `:313`) and checks only its path. `extract` runs
  Home Assistant's code and its PyPI set on a hosted runner with sudo; the
  run's `ACTIONS_RUNTIME_TOKEN` is readable there (accepted as feasible in
  CR-P1-sup-03, "Cacheract"). With the artifact service's delete
  (what `upload-artifact`'s `overwrite: true` uses) an exfiltrated token can
  replace `catalog-tree` between `build`'s upload and `push`'s download
  (seconds: runner allocation for `push`). **U:** that the token stays valid
  after `extract` ends and may delete another job's artifact in the same
  run. If it holds, the threat model's primary adversary (HA/PyPI supply
  chain) gets a `regen/*` PR signed by the real regen App, whose
  `hacatalog.go` adds e.g. an `init()`; tests/lint/CodeQL pass on valid
  code, auto-merge lands it, classify admits it, the owner approves a
  data-only report and ten consumers import it.
- **What the owner sees at approval (M).** The deployment review of env
  `release` for run "Release: tag a merged regeneration"; the report is an
  artifact/log line of `classify` listing hadiff facts over `data/` only;
  nothing names `hacatalog.go` or any non-data commit since `BASE`.
- **Why medium, not high (I).** A human gate exists and the code is
  visible in `main`'s history/PR list if looked at; both routes need a
  precondition (key leak; or HA supply-chain compromise + token theft +
  artifact replacement, partly U). Why not low: the approval is the single
  human control of decision 11, and it is shown the wrong thing; impact is
  code execution in every consumer of the next tag.

## Fix check

- (1) stamp-only check on `hacatalog.go` — **right, but needed in both
  places, and `push` matters most**: in `push` (before the commit) it blocks
  the artifact route before anything reaches `main`, with `sed`/`diff`
  only (keeps "git and gh only"):
  `diff <(sed -E 's/^(const Snapshot(Version|Ref) = )".*"$/\1X/' hacatalog.go) <(sed -E '…same…' "$IN/hacatalog.go")`
  against the checked-out base. In `classify` it catches path (a) after the
  merge (code is on `main` but not tagged; the failure issue fires). Squash
  merges apply only the PR's own diff, so `SHA^` vs `SHA` differs only in the
  stamp lines even if `main` moved — no false positive.
- (2) recompute `gen_vocab.go` in classify — **redundant** with required
  `lint` (enforce_admins, App not in a bypass list); keep only if the App
  holds `workflows` permission (U). Optional.
- (3) list non-`data/`/non-`gen_vocab.go` paths and commits `BASE..SHA` in
  the report — **necessary**: (1) does not cover path (b). Minimal addition:
  in `classify`, fail loudly (not `release=false`) when the PR author is the
  regen bot and the head is not `regen/*` in this repo.
- Guard: a script-level test (bats-like shell test or Go test under
  `script/`) feeding a stamp-only and a stamp+code `hacatalog.go` pair to the
  check.

## Rows

| ID | sev → verified | verdict | evidence | fix comment |
| --- | --- | --- | --- | --- |
| CR-P2-sup-01 (held) | medium → **medium** | confirmed, reach wider than stated | M workflows `:70-80`, `:105-107`, `:128-143`, `:228`, `:309-313`; M protection (0 approvals, no restrictions), env `regen`; I/U artifact replacement | (1) in `push` **and** `classify`; (3) required; (2) optional; plus loud failure for a regen-bot PR off `regen/*` (V-02) |
| CR-P2-V-01 (new, verifier) | — → medium, **folded into sup-01** | new route to sup-01 without the key: `catalog-tree` replaced via `extract`'s runtime token | I; U token lifetime/cross-job delete | closed by sup-01 fix (1) in `push`; also fold into threat model next to CR-P1-sup-03 |
| CR-P2-V-02 (new, verifier) | — → low, folded into sup-01 | a regen-bot PR from a non-`regen/` branch is skipped quietly (`release=false`) | M `tag-on-regen-merge.yml:70-80` | fail with the issue when author = regen bot and head ≠ `regen/*`; part of sup-01's fix |
| CR-P2-sup-02 (held) | low → low | confirmed | M `gh api …/rulesets/28322317`: rules update, deletion, non_fast_forward, creation; bypass role 5 + Integration 5976071 `always`; immutable releases on | the two-ruleset split is right and minimal |
| CR-P2-sup-03 | low → low | confirmed | M `release-on-tag.yml` jobs `verify`, `create_release (needs: verify)`, no `report-failure` | as proposed |
| CR-P2-sup-04 | low → low | confirmed (I) | M `regenerate-container.sh:19`, `:54`, `:69-78`; I rootless mapping; U not run (no podman) | `--userns=keep-id` for podman is the minimal fix |
| CR-P2-sup-05 | low → low | confirmed | M `:113` equality only | `sort -V` refusal right; dispatch needs write, so low |
| CR-P2-gen-10 | low → low | confirmed | M `extract.py:622-630`, `:707-711` (`optional=True` → `[]`) | as proposed |
| CR-P2-doc-13 | low → low | confirmed | M `git diff 91c578b..347b877 -- data/`: `"aqi": []` → `[""]`; `CHANGELOG.md` has no unit/`""` line | as proposed |
| CR-P2-sup-07 (note) | note → note | confirmed | M `regenerate.sh:69-70` exits before `stamp.sh`; Go set up in `extract` | drop the step |
| CR-P2-sup-09 (note) | note → note | confirmed | M protection checks: no `vuln` | owner decision |
| CR-P2-doc-15 (note) | note → note | confirmed | M `hacatalog_test.go:449`, `:485` name `make regenerate`; `Makefile:103-107` refuses | name `make generate` |

Phase-1 delta (IDs 100+, sup-150..157): re-read with the rows above; besides
V-01/V-02 nothing new. sup-150 (base pinned) is what makes fix (1)'s
`push`-side diff exact.

New confirmed medium: CR-P2-sup-01 (with V-01 folded in).

converged: no
