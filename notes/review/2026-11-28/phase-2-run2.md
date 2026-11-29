# Phase 2 run 2 — full cut (go-ha-catalog)

- **Code:** HEAD `0fe2d35` (branch `review/p2`, main `347b877`), 9 commits
  `347b877..0fe2d35` (15 files, +403/−69). Worktree unchanged except this
  report and `held/phase-2-run2-held.md`. The untracked
  `phase-2-run1-held.md` and `phase-2-run1-verify.md` were left alone.
- **Date:** 2026-11-29. Full-cut reader (Opus), read-only, no sub-agents.
- **Weight:** every changed line of `347b877..HEAD` was read. The three
  pipeline workflows were re-read in full, as was every path a privileged job
  executes. Each run-1 row was re-checked. The rest of the pipeline was read
  adversarially for one question: who can make code reach a tag without the
  owner seeing it.
- **Run:** `GOMAXPROCS=2 go test -p 2 -count=1 . ./script/...` gave 4 × ok.
  `gofmt` on a scratch file showed that `const SnapshotRef = "a"; func init()
  {…}` is rewritten onto two lines, so the required `lint` gofumpt step
  (`ci.yml:47`) catches it. Data checks with `jq`, comparing `data/` against
  `91c578b`: `number_device_class_units` aqi/ph are `[""]` and power_factor
  is `["","%"]`; `converters.unitless` gained `""`; `allowed` was added on
  exactly alarm `supported_features`, vacuum `supported_features` and light
  json `supported_color_modes`; groups appear on 30 of 32 platforms (not on
  `device_automation` or `tag`) and on `availability`/`availability_topic` of
  the entity-common and device-discovery schemas.
- **Not run:** `make check`, repo-wide lint, any container (podman is not
  installed), actionlint/zizmor.
- **Settings (GET):** unchanged since run 1. Ruleset 28322317 still has
  `update`, `deletion`, `non_fast_forward` and `creation`, with bypass for
  admin role 5 and Integration 5976071, both `always`. No second ruleset
  exists yet, so `held/phase-2-settings.sh` has not run. `main`: 8 checks
  (no `vuln`), strict, 0 approvals, `enforce_admins`, no restrictions. Env
  `release`: reviewer SukramJ, custom branch policy. Env `regen`: protected
  branches. Latest tag `v0.4.0`. `held/phase-2-settings.sh` was read, not
  run. It is right: a PUT keeps 28322317 with no bypass, and a POST adds a
  creation-only ruleset with the App and admin as bypass. Its PUT sends every
  field the endpoint needs.

Rows are sorted by severity. All are open. Each row gives the claim with
**M:** (measured) and **I:** (inferred) kept apart, then a fix.

| ID | sev | status | finding |
| --- | --- | --- | --- |
| (held) CR-P2-sup-30 | medium | open | held |
| CR-P2-sup-31 | low | open | **The complete release report exists, but not where the owner approves.** **Where:** `tag-on-regen-merge.yml:142` (the log shows only `hadiff.json`, which covers data facts), `:147-154` (the commit and file lists go into `report/hadiff.txt`), `:156-163` (that file reaches only the `hadiff-report` artifact). No `$GITHUB_STEP_SUMMARY`. The owner first sees the text in the tag message, after approving. `CLAUDE.md:163-178` does not say where to read the report. **M:** the lines. **I:** to see "Commits since" and "Files changed" before approving, the owner has to download a zip. Run 1's sup-01 fix (3) is complete in content but not in visibility, and this is the one human gate (decision 11). Smaller points in the same lines: `git diff --stat` shortens long paths to the terminal width (80 when not a tty), and `':(exclude)data'` hides any file under `data/` that is not a table. Such a file still ships, because the embed is `all:data` (`hacatalog.go:48`). **Fix:** append the report inside a fenced block to `$GITHUB_STEP_SUMMARY` in `classify`, so it shows on the run page next to "Review deployments". Use `git diff --name-status` (or `--stat=200`). Exclude only `data/<table>` from `script/tables.txt`, not all of `data/`. Add one sentence to CLAUDE.md: "read the run summary before approving". |
| CR-P2-sup-32 | low | open | **The README's "podman or docker" still fails under rootless docker, and the new comment says it works.** **Where:** `script/regenerate-container.sh:54-60` ("Docker (rootful or rootless) takes the uid directly"), `:57` (`basename "$ENGINE"`). **M:** the lines. **I:** rootless docker maps container root to the host user, just as rootless podman does. `--user $(id -u)` is then a sub-UID that owns neither `$OUT` nor `$CORE`, so the problem run-1 sup-04 described for podman remains for rootless docker. A `docker` that is podman's shim (`podman-docker`) also takes the `--user` branch. A podman volume created by the pre-fix script was chowned in the old mapping and is not writable under keep-id. All of these fail loudly and only locally. **Fix:** decide by engine behaviour, not by name (`"$ENGINE" info` reporting rootless, or `docker info -f '{{.SecurityOptions}}'` containing `rootless`), and use `--userns=keep-id` for podman. For rootless docker, run as container root, which is the host user there. Correct the comment. Alternatively, have the README name rootful docker or podman only. |
| CR-P2-sup-33 | low | open | **Key names from the extraction reach the report, the tag message and the release body unescaped.** **Where:** `script/hadiff/main.go:368-373`, `:186` (paths are built from raw JSON keys, while values go through `asJSON`); `tag-on-regen-merge.yml:239` (the report becomes the tag message); `release-on-tag.yml:74-79` (the tag body goes inside a fenced block of the release notes). **M:** the lines. **I:** the extraction is untrusted (decision 6). A key that contains a newline or three backticks can add lines to the report the owner approves, for example a fake "Files changed …: (none)" section ahead of the real one, or a fake verdict line. It can also break out of the release body's code fence into markdown (links, images, mentions). This is lower than CR-P2-sup-30 because the real sections still follow and the data change is the attacker's to choose anyway. **Fix:** in hadiff, print each path segment with `strconv.Quote` when it is not `[A-Za-z0-9_.-]+`, or refuse such keys in `take-data.sh` or a test (`TestTableKeysArePlain`). In `release-on-tag.yml`, use a longer fence, or indent the notes instead of fencing them. |
| CR-P2-sup-34 | note | open | **`catalog-report` is not covered by the build digest.** **Where:** `regenerate-on-ha-release.yml:252-257` (the digest covers the tree only), `:315-319`, `:396` (the report goes into the PR body). **I:** the run-1 V-01 route, if it holds (U), can still replace the PR body text. Classify recomputes everything, so only the PR's description is affected. **Fix:** add `report/hadiff.txt` to the digest, or regenerate the body text in `push` from the verified tree. |
| CR-P2-sup-35 | note | open | **The stamp-only check is not end-anchored and has no guard.** **Where:** `regenerate-on-ha-release.yml:337-339`, `tag-on-regen-merge.yml:110-112` (`^const Snapshot(Version|Ref) = ` with nothing after it). **M:** a one-line `const SnapshotRef = "x"; func init() {…}` passes both `grep -v` diffs. `gofmt` splits that line, so the required `lint` gofumpt step (`ci.yml:47`) is what actually stops it. **I:** the checks hold only together with a required check that runs in another workflow. Run 1's proposed guard (a fixture or test feeding a stamp-only file and a stamp-plus-code file to the check) was not built (`phase-2-fix-go.md` lists none). **Fix:** use `'^const Snapshot(Version|Ref) = "[0-9A-Za-z.+-]*"$'` in both places, and add the fixture test. |
| CR-P2-sup-36 | note | open | **The digest step cannot fail on a hashing error.** **Where:** `regenerate-on-ha-release.yml:256-257`. `echo "sha256=$(…)"`: a failing `sha256sum` inside the substitution does not fail `echo` under `set -e`. **I:** today this is harmless, because `push` refuses an empty or mismatching `TREE` and the path list is checked first. But build would publish the hash of a partial list without a word. **Fix:** `SUM="$(…)"` on its own line (an assignment propagates the failure), then `echo "sha256=$SUM"`. |
| CR-P2-doc-37 | note | open | **CHANGELOG says "filled on every platform".** **Where:** `CHANGELOG.md:42`. **M:** 30 of 32 platforms carry a group; `device_automation` and `tag` carry none. **Fix:** "on every entity platform", or "where Home Assistant declares one". |

Not a finding: issue #29 "Regeneration failing" is presumably still open. It
was not re-checked this run.

## Run-1 rows re-checked

| ID | Verdict |
| --- | --- |
| CR-P2-sup-01 (held) | **Mostly closed.** The stamp-only `hacatalog.go` check is in `push` (`:335-339`, against the exact base) and in `classify` (`:108-112`, `SHA^` vs `SHA`, squash-exact). Together with gofumpt in required `lint` (see sup-35), `hacatalog.go` can no longer carry code. `gen_vocab.go` is pinned by required `lint` codegen (`ci.yml:55-65`). The report now lists every commit and every non-generated file since `BASE` (`:147-154`). Residuals: the report is not visible at approval (sup-31), and V-02 plus the privileged run of `next-version.sh` remain (held sup-30). |
| CR-P2-V-01 (verify) | **Closed for `catalog-tree`.** `build` digests the exact uploaded set (`:252-257`) as a job output, and `push` recomputes it over the download, failing on a mismatch (`:332-334`), after the exact-path check. An attacker who pre-uploads a `catalog-tree` causes only a name conflict (DoS, loud). `catalog-report` is not digested (sup-34). U: whether `extract`'s runtime token can write another job's outputs is untested. Job outputs are set through each job's own runner channel. |
| CR-P2-V-02 (verify) | **Open.** `tag-on-regen-merge.yml:74-80` is unchanged. Its code now shows in the next report (sup-01 fix 3), but see held sup-30. |
| CR-P2-sup-02 (held) | **Open (owner settings).** `held/phase-2-settings.sh` is correct (see header). Not yet run. |
| CR-P2-sup-03 | **Closed** (`release-on-tag.yml:95-116`, issue "GitHub release failing"). |
| CR-P2-sup-04 | **Closed for rootless podman** (`--userns=keep-id`, chown as keep-id root, which leaves `/core` owned by the caller so git sees no dubious ownership). New residual for rootless docker and the podman-docker shim: sup-32. |
| CR-P2-sup-05 | **Closed** (`:118-123`: `sort -V`, refused without `force` and loud through `report-failure`, which now needs `resolve`). An empty `CURRENT` passes, which is acceptable. |
| CR-P2-sup-06 | **Closed by documentation** (`CLAUDE.md:177-178`). |
| CR-P2-sup-07 | **Closed** (Go setup gone from `extract` and `reproduce.yml`; `regenerate.sh` calls Go only after the `EXTRACT_ONLY` exit, `:69-70`). |
| CR-P2-sup-08 | **Closed, better than proposed.** A separate `resolve` job runs before any untrusted code (`:57-124`). `extract` checks out its commit, and `build` (`:217-218`), `push` (`:350-351`) and `report-failure` take the identity from `resolve`. `extract` has no outputs any more. The skip, `needs` and `if` chain was checked: a skip leaves `extract`, `build` and `push` skipped and is not a failure. |
| CR-P2-sup-09 | **Open (owner).** `vuln` is still not required (GET). |
| CR-P2-gen-10 | **Closed** (`extract.py:631-632`, `:712-716`). A missing validator fails once `child_devices` or `components` is optional in the bundle schema. Before 2026.11, `child_devices` is absent and `components` is Required, so `[]` stays legitimate. `out["device_discovery_schema"]` is set at `:590`, before the lambda runs. |
| CR-P2-gen-11 | **Closed** (`main.go:336-353`: `len(av)==0` makes the first keys additive and an empty group list is skipped; `TestEmptyGroupListIsNoConstraint` and `TestRequiredKeyInAFormerlyEmptyObjectIsAdditive` pass). The early return also covers any empty object, including a schema `keys: {}`. That is consistent with the documented rule ("an object that recorded none"). |
| CR-P2-gen-12 | **Closed** (`:375-379`; `constraint` skips an emptied group list, `:324-325`). The verdict stays "additive" rather than "identical", because `treesDiffer` decides that (`TestVanishedConstraintIsAdditive`). A vanished `type` is now additive, as stated in the fix map. |
| CR-P2-doc-13 | **Closed.** Every data claim in the new CHANGELOG lines was measured (header). One wording note: doc-37. |
| CR-P2-doc-14 | **Closed** (`next-version.sh:7-9`, `:17`; `release-on-tag.yml:6-8`; README `:68-77` and CLAUDE.md `:113-124` use one wording, which matches hadiff's `added` and `constraint`). |
| CR-P2-doc-15 | **Closed** (`hacatalog_test.go:449`, `:485` name `make generate`). |
| CR-P2-doc-16 | **Closed** (`CLAUDE.md:173-178`, matching `tag-on-regen-merge.yml:173-178`). |

No run-1 row regressed. Of the new rows, one is medium (held), three are low
and four are notes.

## Who can put code into a tag without the owner seeing it (HEAD)

- **A regeneration PR:** cannot. Its paths are allow-listed, `hacatalog.go`
  may change only in the stamp lines (gofumpt-enforced), `gen_vocab.go` is
  pinned to `data/`, and `data/` is embedded, not executed.
- **A non-regeneration PR** (owner; anyone holding the regeneration App key;
  Dependabot, which never auto-merges actions or docker here): it lands with
  green checks and 0 approvals, and is skipped quietly (V-02). Its files
  appear in the next report, but only in the artifact (sup-31). If it edits
  `script/next-version.sh`, it gets the release token after the next
  approval and can tag any commit (held sup-30).
- **The release App key / admin bypass:** today these can still move or
  delete tags (sup-02, settings pending).
- **The extraction** (Home Assistant or PyPI supply chain): it cannot change
  the built tree (digest). It can still shape the data, the report text
  (sup-33) and the PR body (sup-34).

## Coverage

Read in full at HEAD: `.github/workflows/regenerate-on-ha-release.yml` (449),
`tag-on-regen-merge.yml` (267), `release-on-tag.yml` (116); `CLAUDE.md`;
`script/Dockerfile.regen`; `held/phase-2-settings.sh`; notes:
`phase-2-run1.md`, `phase-2-fix-go.md`, `held/phase-2-run1-held.md`,
`held/phase-2-run1-verify.md`.

Read in part (every line of the delta plus the named context):
`script/regenerate-container.sh` (`:1-100`); `script/extract.py`
(`:590-740`); `script/hadiff/main.go` (delta, `:178-197`, `:330-420`, function
list); `script/hadiff/main_test.go` (delta); `script/next-version.sh`
(delta); `script/regenerate.sh` (`:60-75`, grep for Go); `.github/workflows/ci.yml`
(`:40-80`); `.github/workflows/reproduce.yml` (delta, grep for Go);
`CHANGELOG.md` (`:20-45` and delta); `README.md` (delta; Aspects and Method
in the plan); `hacatalog_test.go` (delta); `hacatalog.go` (`:44-48`, the
stamp lines); `notes/review/2026-11-28/decisions.md` (rows 1–20).

Unchanged since `347b877` and read in full in run 1, not re-read beyond grep
(run-1 coverage applies): `codeql.yml`, `dependabot-auto-merge.yml`,
`.github/dependabot.yml`, `script/take-data.sh`, `script/stamp.sh`,
`script/tables.txt`, `script/gen/*`, `script/internal/vocab/*`,
`gen_vocab.go`, `copies_test.go`, `pins_test.go`, `Makefile`, `NOTICE.md`,
`.claude/*`, `.golangci.yaml`, `.gitignore`, `go.mod`, `LICENSE`, fuzz seeds.
Checked by run: `go test` over `.` and `./script/...` (4 × ok).

`data/*.json`: sampled with `jq` for every CHANGELOG claim in the delta
(`relations.json`, `units.json`, `mqtt.json`, all against `91c578b`).
