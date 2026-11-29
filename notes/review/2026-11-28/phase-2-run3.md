# Phase 2 run 3: full cut and verification (go-ha-catalog)

- **Code:** HEAD `3cda859` (branch `review/p2`, main `347b877`). The run-2
  fix commit `3cda859` touches 6 files (+193/−19). The whole delta
  `347b877..HEAD` is 16 files (+586/−78). The worktree is unchanged except
  for this report and `held/phase-2-run3-held.md`. The untracked
  `phase-2-run1-held.md` and `phase-2-run1-verify.md` were left alone.
- **Date:** 2026-11-29. One Opus agent reads and verifies, read-only, with no
  sub-agents.
- **Weight:** every line of `3cda859` was read. The three pipeline workflows
  were re-read in full, as was every path that runs next to a token. Every
  run-2 row was re-checked against HEAD. The question was the one from run
  2: who can make code reach a tag without the owner seeing it?
- **Run:** `GOMAXPROCS=2 go test -p 2 -count=1 . ./script/...` gave 4 × ok,
  and `bash -n` passes on `regenerate-container.sh` and `next-version.sh`.
  The following ran in the scratchpad (outside the repository):
  - hadiff built at `v0.4.0` and at HEAD, both run on `v0.4.0:data` →
    `HEAD:data` (sup-51);
  - HEAD's hadiff on a key that contains newlines, piped through the
    workflow's sanitiser (sup-52);
  - the sanitiser on `"µg/m³"` (sup-53);
  - a throwaway repo that commits a `.gitattributes` and then runs
    `git archive` (sup-54);
  - the anchored stamp regex against `hacatalog.go` (2 matches).
- **Not run:** `make check`, repo-wide lint, any container,
  actionlint/zizmor.
- **Settings (GET), unchanged since run 2:**
  - Ruleset 28322317 still has `update`, `deletion`, `non_fast_forward` and
    `creation`, with bypass for RepositoryRole 5 and Integration 5976071,
    both `always`. No second ruleset exists, so `held/phase-2-settings.sh`
    has not run. It was read again and is still correct.
  - `main`: 8 checks (no `vuln`), strict, 0 approvals, `enforce_admins`.
  - Squash merge only; auto-merge on.
  - Env `release`: reviewer SukramJ, custom branch policy `main`.
  - Env `regen`: protected branches.
  - Latest tag `v0.4.0`. Issue #29 "Regeneration failing" is open.
  - Home Assistant's latest stable is **2026.11.3**; the catalog is at
    2026.10.4.

## Run-2 rows re-checked

| ID | Verdict |
| --- | --- |
| CR-P2-sup-30 (held, medium) | **Closed, with no new hole.** See the argument below. All four fix points are in, except the explicit "successor of `BASE`" check in the tag job. That check is not needed, because `VERSION` now comes from a job without secrets that runs the tools of the last release tag (`tag-on-regen-merge.yml:161-165`). The tag job checks the version's shape (`:252`) and that the base is still the last release (`:249-250`). V-02 is closed: a merge by the regeneration App from a branch outside `regen/` now fails loudly (`:79-84`). The settings split (fix point 4) is still with the owner (sup-02). |
| CR-P2-sup-31 (low) | **Closed in its core point (visibility).** The whole report goes into `$GITHUB_STEP_SUMMARY` in a `~~~~text` fence (`:180-182`), on the run page where the owner approves. Residuals, not done: `git diff --stat` still shortens long paths, `':(exclude)data'` still hides files in `data/` that are not tables, and CLAUDE.md does not say "read the run summary before approving". All three are in CR-P2-sup-55. |
| CR-P2-sup-32 (low) | **Partly closed; the fix has a new hole.** Rootless docker is detected (`regenerate-container.sh:62`). But on a fresh volume, the one-off chown (`:78-83`) hands `/venv` to the host uid as seen inside the container. Under rootless docker that is a sub-UID, which the hardened container root (`--user 0:0 --cap-drop=ALL`, `:63`, `:69`) cannot write to. The podman-docker shim still takes the `--user` path. See CR-P2-sup-50. |
| CR-P2-sup-33 (low) | **Partly closed.** The fences can no longer be escaped: there is a 4-tilde fence, `~~~` becomes `~ ~ ~`, and control characters are stripped in the report (`:179`) and in the release body (`release-on-tag.yml:77-79`). Still open, and measured: a key containing a newline still adds lines to the report, because `tr` keeps `\n` and hadiff prints paths raw (`main.go:370-372`). The PR body (`regenerate-on-ha-release.yml:407-409`) still uses a plain triple-backtick fence over the unsanitised report. See CR-P2-sup-52. |
| CR-P2-sup-34 (note) | **Closed.** `build` digests the report (`regenerate-on-ha-release.yml:259-261`), and `push` checks the downloaded report against it before the PR step (`:351-357`). |
| CR-P2-sup-35 (note) | **Closed in substance.** Both checks use `^const Snapshot(Version\|Ref) = "[0-9A-Za-z._-]*"$` (`:341`; `tag-on-regen-merge.yml:121`), the same character set as `stamp.sh`'s `REF` check. It matches both stamp lines at HEAD. The proposed fixture test was not built (note in CR-P2-sup-58). |
| CR-P2-sup-36 (note) | **Closed.** The value is assigned with pipefail, then checked against a 64-hex regex (`:257-261`). |
| CR-P2-doc-37 (note) | **Closed** (`CHANGELOG.md:42`). The new line is longer than the file's wrap width (cosmetic). |
| CR-P2-sup-02 (held) | **Open (owner settings).** |
| CR-P2-sup-09 | **Open (owner):** `vuln` is still not required. |

### CR-P2-sup-30: what can a merged non-regeneration PR still make the release App do?

Setup: someone who holds the regeneration App key (or the owner, or
Dependabot on a Go module) lands a PR with green checks and 0 approvals,
from any branch.

1. **Its own merge gives the release App nothing to do.** The PR is not
   from `regen/`, so `classify` either sets `release=false` (any other
   author) or fails loudly (the regeneration App outside `regen/`,
   `:79-84`). `tag` does not start.
2. **At the next real regeneration merge**, `SHA` is that regeneration's
   squash commit. Classify checks that it touches only generated paths
   (`:116-118`) and changes only the stamp lines of `hacatalog.go`
   (`:121-123`). Everything the token step uses comes from places the PR
   cannot reach:
   - `BASE`: the tag list, which only the release App and the owner can
     write `v*` tags to;
   - `BUMP` and `VERSION`: the tools of `BASE`, built from a worktree of
     the last tag (`:144-145`, `:153`, `:163`);
   - the report: built in the same job and sanitised;
   - `SUBJECT`: built in the tag step from the stamp line of `SHA`, whose
     form classify has checked.

   The tag job runs `actions/checkout`, `actions/download-artifact` and
   built-in git commands (`tag`, `show`, `config`, `push`). Nothing from the
   tree runs: no hook, no `.git/config` and no filter driver comes from the
   tree. The token's whole reach is one tag, `VERSION`, at `SHA`, pushed
   without `--force`, so even today's ruleset with bypass does not let it
   move a tag.
3. **So the PR's code reaches a tag only inside `SHA`'s tree.** That happens
   after the owner has approved a run page that lists the PR's commit and
   its files under "Commits since" and "Files changed". This is the intended
   gate (decision 11).

What the PR can still influence:

- **The workflow files themselves.** Changing them needs the `workflows`
  permission. Only the owner has it. Dependabot updates to Actions are
  never auto-merged. That the regeneration App lacks it is **I**, carried
  from runs 1 and 2; App permissions cannot be read with a user token.
- **`go.mod`'s `go` line**, which `setup-go` reads at `SHA`. It can only
  choose an official toolchain, and the `BASE` worktree may raise it via
  GOTOOLCHAIN from the checksummed proxy.
- **`.gitattributes` on the `SHA` side of `git archive`** (CR-P2-sup-54,
  note).
- **The report's file list**, through truncation and the `data/` exclusion
  (CR-P2-sup-55).

None of these runs code next to the token or changes what is tagged. sup-30
is closed.

**Trade-off of "last release's tools".** It is sound as a security rule:
the code that judges a release has been approved once, by the owner, as
part of an earlier tag. It costs correctness for exactly one release after
every change to hadiff, `script/internal/vocab` or `next-version.sh`. That
cost is real now (CR-P2-sup-51). On `v0.4.0:data` → `HEAD:data`, `v0.4.0`'s
hadiff gives **`additive`/`minor` (→ v0.4.1)**, while HEAD's gives
**`breaking`/`major` (→ v0.5.0)**. Home Assistant 2026.11.3 is already out,
so the first daily poll after this review merges will regenerate, auto-merge
and ask the owner to approve "Release v0.4.1 — minor". The only guard
against that is a workflow comment (`:28-30`). Hand-cutting v0.5.0 works
only if it happens before that poll, or if the owner rejects the v0.4.1 run.
I therefore rate the trade-off sound in principle but under-guarded: make
the tool change loud (fix in sup-51) instead of relying on a comment.

## New rows (run 3)

Rows are sorted by severity. All are open. Each row keeps **M:** (measured)
and **I:** (inferred) apart.

| ID | sev | status | finding |
| --- | --- | --- | --- |
| CR-P2-sup-51 | low | open | **The first release after this review is judged by v0.4.0's hadiff, which calls the review's breaking data change additive. The next poll will ask the owner to approve it as v0.4.1.** **Where:** `tag-on-regen-merge.yml:28-30` (the only mention), `:144-165` (tools from `BASE`); `CLAUDE.md:160-172` ("computes hadiff's verdict", with no mention of the last release's tools or of cutting by hand). **M:** `v0.4.0`'s hadiff on `v0.4.0:data` → `HEAD:data` gives `{"verdict":"additive","bump":"minor"}` and no detail. HEAD's hadiff gives `breaking`/`major` with the `exclusive`, `allowed` and `device_info_required_one_of` facts. Home Assistant's latest stable is 2026.11.3, while `SnapshotVersion` is 2026.10.4. **I:** after this merge, the next 05:17 UTC poll regenerates 2026.11.3, the PR auto-merges, and classify sets `BASE=v0.4.0`. The run page then says "Release v0.4.1 — minor since v0.4.0". Its report text has no data detail, only the commits and files that were changed. Approving it ships the CHANGELOG's breaking changes as a patch release, with a `feat(catalog):` subject that has no `!`. The same thing happens, in a smaller way, after every later hadiff fix. The owner's approval still stands between the two, hence low. But that approval is given against a wrong verdict, and the manual step lives only in a comment. **Fix:** (1) In `classify`, when `git diff --quiet "$BASE" "$SHA" -- script/hadiff script/internal script/next-version.sh` fails, refuse with `::error::release tools changed since $BASE — cut this release by hand` (the issue opens). Alternatively, also run `SHA`'s hadiff, which is harmless in a job without secrets, take the stricter of the two bumps, and print both verdicts in the summary. (2) Add one sentence under "Versioning and release" in CLAUDE.md. (3) Operationally, for this merge: push `v0.5.0` by hand right after merging `review/p2` and before the next poll, or disable `regenerate-on-ha-release.yml` until it is tagged. |
| CR-P2-sup-50 | low | open | **Rootless docker still fails on a fresh venv volume.** **Where:** `script/regenerate-container.sh:62-63` (`--user 0:0` under rootless docker), `:69` (`--cap-drop=ALL`), `:78-83` (one-off `chown $(id -u):$(id -g) /venv` as container root; `ROOTFLAGS` is empty for docker). **I:** under rootless docker, container root is the host user, and uid `$(id -u)` inside the container maps to a sub-UID. The chown therefore hands `/venv` to that sub-UID. The install run is container root without `CAP_DAC_OVERRIDE`, and the volume is mode 755 and owned by uid 1000 in the container, so `python -m venv /venv` gets "Permission denied". A podman-docker shim (`docker` → podman) still fails `info --format '{{.SecurityOptions}}'` (podman has no such field), so it takes the `--user uid` path, which run 2 showed to be wrong for rootless podman. Both cases fail loudly and only locally; nothing was run (no container runs). **Fix:** compute the owner once. Under rootless docker, skip the chown (a fresh volume is owned by container root, which is the caller), or chown `0:0`. Detect podman by behaviour (`"$ENGINE" version --format '{{.Client.Os}}'` fails on docker; or `"$ENGINE" info --format '{{.Host.Security.Rootless}}'`), not by name. |
| CR-P2-sup-52 | low | open | **Residual of CR-P2-sup-33: a key name in the extraction still adds lines to the approved report, and the PR body still uses a fence that can be escaped.** **Where:** `script/hadiff/main.go:370-372` (paths joined raw), `tag-on-regen-merge.yml:179` (`tr -cd '[:print:]\n'` keeps newlines); `regenerate-on-ha-release.yml:407-409` (triple-backtick fence over the unsanitised `hadiff.txt`). **M:** a required key `"x\n\nFiles changed since v0.4.0 besides data/ and gen_vocab.go:\n  (none)\n"` added to `entity_common_schema` makes HEAD's hadiff plus the sanitiser print a fake "Files changed … (none)" section inside the tightened-facts list. The real sections still follow, as in run 2. **Fix:** as in run 2. In hadiff, print a path segment with `strconv.Quote` (or `QuoteToGraphic`) when it is not `[A-Za-z0-9_.-]+`, or refuse such keys in a test or in `take-data.sh`. In the PR body, use the same `~~~~text` fence and sanitiser as the release body. |
| CR-P2-sup-53 | note | open | **The sanitiser deletes every non-ASCII byte, so the report loses exactly the unit spellings this catalog cares about.** **Where:** `tag-on-regen-merge.yml:179`, `release-on-tag.yml:78` (`LC_ALL=C tr -cd '[:print:]\n'`). **M:** `unit "µg/m³" -> "μg/m³"` becomes `unit "g/m" -> "g/m"`. The em dash in hadiff's section titles disappears too. **I:** a change between U+00B5 and U+03BC (CLAUDE.md, `AMBIGUOUS_UNITS`), or `°C` against `C`, reads as "nothing changed" in the text the owner approves and in the release notes. **Fix:** escape in hadiff (`strconv.QuoteToGraphic` for paths; `\u` escapes for non-ASCII in `asJSON`), and in the workflows strip only C0 controls and DEL (`tr -d '\000-\011\013-\037\177'`), or keep UTF-8 and drop only bidi and format characters. |
| CR-P2-sup-54 | note | open | **`git archive` follows the `.gitattributes` of the tree being released, so classify's hadiff can see other bytes than the ones the Go embed ships.** **Where:** `tag-on-regen-merge.yml:150-151`. **M:** in a throwaway repo, a committed `.gitattributes` with `data/a.json export-subst` and `data/b.json export-ignore` made `git archive HEAD data` put the commit hash in place of `$Format:%H$` and leave out `b.json`. **I:** a non-regeneration PR can add such a file. `export-ignore` only makes the verdict louder (a missing table counts as breaking). `export-subst` matters only with placeholders in the extraction. The `.gitattributes` would show under "Files changed". **Fix:** materialise blobs without attributes (`git ls-tree -r --name-only "$REV" data \| while read -r f; do git cat-file blob "$REV:$f" > …; done`, or `git --attr-source=<empty tree> archive`), or refuse any `.gitattributes` in `classify`. |
| CR-P2-sup-55 | note | open | **Residuals of CR-P2-sup-31.** **Where:** `tag-on-regen-merge.yml:178` (`git diff --stat`, which shortens paths at 80 columns when there is no tty; `':(exclude)data'` hides files in `data/` that are not tables but still ship through `all:data`); CLAUDE.md does not say where to read the report before approving. **Fix:** use `git diff --name-status`, exclude only `data/<table>` from `script/tables.txt`, and add one sentence to CLAUDE.md, "read the run summary before approving". |
| CR-P2-doc-57 | note | open | **Stale or duplicated wording around "latest".** **Where:** `script/next-version.sh:30-32` ("`--latest` … the base tag-on-regen-merge.yml classifies against"). No workflow calls `--latest` any more: the same filter is now inlined in `tag-on-regen-merge.yml:135` and `:249`, which makes three copies. **Fix:** fix the comment (or drop `--latest`) and name the one filter in one place, for example a comment that cross-references the three copies. |
| CR-P2-sup-58 | note | open | **Small residuals in the push job.** **Where:** `regenerate-on-ha-release.yml:348-350` (the comment "One pull request per regeneration…" now sits above the new "Check the report is build's" step instead of the PR step); the stamp-only fixture test proposed in run 1 and run 2 (sup-35) was not built. **Fix:** move the comment; add a test that feeds a stamp-only file and a stamp-plus-code file to the regex (for example in `copies_test.go` style, read from both workflows). |

No run-2 row regressed. No new row is high or medium. There are three new
lows (sup-50, sup-51, sup-52) and five new notes. sup-51 is time-critical
for the merge of `review/p2` (see its fix (3)).

## Aspects (plan README "Aspects")

- **Supply chain and release automation:** sup-30 is closed. New: sup-51,
  sup-54, sup-55.
- **Secrets and tokens in workflows:** the release token's step runs git
  only. The regeneration token's step runs git and gh only, unchanged.
  `persist-credentials: false` everywhere, and the token goes into a one-off
  header.
- **Data correctness, generator determinism, the API, the concurrency of
  the lazy decode:** no Go or extractor change since run 2. 4 × ok.
- **Tests and guards:** sup-58 (the fixture test is still missing). Run 2's
  proposed grep guard for "no `script/` next to `steps.app.outputs.token`"
  was not built either. It is now redundant with the git-only tag step, but
  it would keep that step git-only.
- **Docs against code:** sup-51 (CLAUDE.md silent), doc-57.

## Coverage

Read in full at HEAD:

- `.github/workflows/`: `tag-on-regen-merge.yml` (298),
  `regenerate-on-ha-release.yml` (461), `release-on-tag.yml` (116),
  `reproduce.yml` (111), `ci.yml` (115), `codeql.yml`,
  `dependabot-auto-merge.yml`;
- `.github/dependabot.yml`;
- `script/`: `next-version.sh`, `regenerate-container.sh`, `take-data.sh`,
  `stamp.sh`, `Dockerfile.regen`, `tables.txt`, `regenerate.sh`;
- `.claude/settings.json`;
- `CLAUDE.md`;
- `held/phase-2-settings.sh`;
- the whole diff of `3cda859`;
- notes: `phase-2-run2.md`, `held/phase-2-run2-held.md`.

Read in part:

- `script/hadiff/main.go`: `writeText`, `:175-197`; path joining,
  `:360-400`; the delta `347b877..HEAD`;
- `script/extract.py`: the delta;
- `hacatalog.go`: `:30-50`;
- `hacatalog_test.go`: the delta;
- `CHANGELOG.md`: "Unreleased" and the delta;
- `README.md`: the delta;
- `Makefile`: the target list and the `regenerate*` targets;
- `notes/review/2026-11-28/README.md`: "Aspects", "Method";
- `v0.4.0:script/next-version.sh`, `v0.4.0:script/hadiff/main.go`: CLI and
  verdict.

Unchanged since `347b877`, read in full in runs 1 and 2, not re-read
beyond grep:

- `script/gen/*`, `script/internal/vocab/*`, `gen_vocab.go`;
- `copies_test.go`, `pins_test.go`;
- `.claude/agents/*`, `.golangci.yaml`, `.gitignore`, `go.mod`;
- `LICENSE`, `NOTICE.md`, fuzz seeds.

Checked by running: `go test` over `.` and `./script/...`. `data/*.json` was
sampled through hadiff (`v0.4.0` → HEAD, both tool versions) and with `jq`
for the key-injection case.

converged: yes
