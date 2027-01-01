# CLAUDE.md

Guidance for Claude Code (claude.ai/code) when working in this repository.

## Commands

```sh
make setup                        # install the pinned gofumpt and golangci-lint (as CI)
make check                        # vet + fmt-check + lint + race tests — the gate
make test                         # race tests only
make fuzz-smoke                   # every Fuzz target for 10 s
make regenerate-container         # full regeneration, HA's code confined to a container (TAG=… optional)
make generate                     # only re-run the Go codegen from committed data/
make snapshot-version             # the embedded HA CalVer
go test -run TestName ./...       # a single test
```

`make setup` installs with `go install`, i.e. into `$(go env GOPATH)/bin`
(`~/go/bin` by default); that directory must be on `PATH`, or `make check`
stops at `fmt-check` with `gofumpt: command not found`.

No external Go dependencies; `go.mod` has no `require` block, and it stays that
way. The extractor's Python venv (`.venv/`) is gitignored and built on demand.

## What this repository is

A **data artifact, not a lookup framework** — the constraint is deliberate and
should be preserved. It ships the Home Assistant MQTT-discovery vocabulary as
an embedded Go module: typed constants for the closed vocabularies, decoded
tables for everything relational. It does **not** decide which device class
suits a parameter, validate a payload, or build a topic. That belongs in
`go-hamqtt`. Resist adding resolution logic here — ten consumers pin this
module and each needs a different policy on top of the same facts.

Recorded as ADR 0070 in openccu-loom.

## Architecture

- `hacatalog.go` — the whole hand-written API: `//go:embed all:data`, the
  `SnapshotVersion`/`SnapshotRef` constants, `ReadFile`/`ReadDir`/`FS`, the
  table types, and the lazily-decoding `Load*` accessors. The `all:` prefix on
  the embed is required, not stylistic.
- `gen_vocab.go` — **generated, never hand-edited.** 28 string types with
  constants, a `String()` and a `Valid()`.
- `data/` — **generated, never hand-edited.**
- `script/extract.py` — the two-stage extractor. Stage 0 reads the JSON Home
  Assistant itself generates (hassfest keeps it current in HA's CI); Stage 1
  imports `homeassistant` and introspects it.
- `script/gen/` — turns `data/enums.json` plus the platform list into Go. It
  fails on a missing vocabulary, on two values that map to one identifier and
  on a malformed snapshot stamp, rather than warn.
- `script/internal/vocab/` — the one rule for which values become constants
  and what they are called; `script/gen` writes it, `script/hadiff` diffs it.
- `script/hadiff/` — classifies a regeneration for the release workflows.
- `script/regenerate.sh` — owns the venv and runs the extractor (Home
  Assistant's code); then, unless `EXTRACT_ONLY=1`, `script/stamp.sh`.
- `script/stamp.sh` — runs `script/gen` and stamps the snapshot constants
  from a validated `data/snapshot.json`; never runs Home Assistant's code.

## Two traps in the extractor, both silent

1. **probatio, not voluptuous.** HA 2026.x aliases `voluptuous` in
   `sys.modules` from `homeassistant/__init__.py`. `import homeassistant` must
   come first, or every `isinstance` check fails and every platform reports
   zero keys with no error. That is why `extract.py` opens with a bare
   `import homeassistant` and a `ruff: noqa: E402`.
2. **`_DEPRECATED_*` unit constants.** `PERCENTAGE` is now
   `UnitOfRatio.PERCENTAGE.value`; `ppm`/`ppb` moved into `UnitOfRatio`. The
   old names survive as placeholder objects
   (`2026.10.4:const.py:811-830`). Walking module globals
   without skipping them bakes dead constants into the catalog. What keeps
   them out is `extract_units` taking only names that start with `UnitOf` —
   none of the placeholders does, so its `_DEPRECATED_` test never fires;
   `TestUnitEnumsAreUnitOfClasses` guards the prefix filter. Deprecated enum
   *members* are not filtered: `MediaPlayerState.STANDBY`, deprecated for
   2026.8.0 (`2026.10.4:components/media_player/const.py:73`, `:83`), is
   extracted and generated like any other member.

A third is generated *around* rather than worked around: `AMBIGUOUS_UNITS`
maps the legacy micro sign U+00B5 to U+03BC. MQTT rewrites a payload's unit
through it before validating it (`2026.10.4:components/mqtt/sensor.py:141-143`,
the device-class check after it at `:148-155`; `number.py:72-76` likewise), so
the legacy spelling is accepted, not refused — but Home Assistant stores
another spelling than the one sent. Emit the canonical form; a mismatch is an
advisory.

## Meta-schemas

`light` and `infrared` carry a `DISCOVERY_SCHEMA` that only validates a
discriminator before dispatching to sub-schemas. Reading it instead of the
sub-schemas yields one key and looks plausible — so `_platform_variants()` is
checked **before** `DISCOVERY_SCHEMA`, and `TestEveryPlatformHasASchema` fails
any platform with fewer than four keys (except `device_automation` and `tag`,
small by nature).

## What cannot be generated

These are Python control flow, not data, and belong in `go-hamqtt` as
hand-ported Go with a source reference comment:

- the cross-field `validate_*` functions in each platform's `vol.All(...)`
  (sensor's `options`/`state_class`/`unit_of_measurement` exclusions, and the
  equivalents in climate, cover, fan, humidifier, text, valve, vacuum,
  device_tracker)
- the `~` topic-base rule: substituted only in values whose key ends in
  `"topic"`
- the loose `PRESET_*` / `FAN_*` / `SWING_*` constants, which HA does not
  treat as exhaustive

## Versioning and release

Module tags are SemVer, held in v0 (`script/next-version.sh`);
`SnapshotVersion` is HA's CalVer. hadiff's verdict sets the bump: **breaking**
— a generated constant removed or changed in value, a data-only fact
removed (a table key, a list member such as a unit, a whole table, a
`required` flip), or a constraint tightened (a key added as required to an
object that had keys, an `allowed` list appearing, a changed `type` or
`discriminator`, an `exclusive`/`inclusive` group appearing or changing, a
`*required_one_of` list appearing or changing unless it is or becomes empty, the first entry of an existing class in a
  table of allowed units or state classes), or a changed feature bit,
  abbreviation or unit rewrite
— bumps the **minor** (`v0.4.0` → `v0.5.0`); **additive** — new constants,
new keys, changed defaults, a constraint that vanished — bumps the patch.
In v0 a breaking change is therefore not a major bump, and consumers'
`dependabot-auto-merge` does not hold it back by itself: the gate is each
consumer's explicit exclusion of go-ha-catalog from auto-merge, and the
owner's approval of the tag job in the `release` environment.
Every API break gets a line and a migration note under "Unreleased" in
`CHANGELOG.md` in the pull request that makes it.

The automatic tag judges a release with the tools of the **last release
tag** (hadiff, `next-version.sh`), never with those of the tree it releases.
So when `script/hadiff`, `script/internal` or `script/next-version.sh`
changed since the last release, the tag job's `classify` fails on purpose
and the release is **cut by hand**: run the current hadiff over the last
release's `data/` and main's, pick the bump with `next-version.sh`, and push
an annotated tag whose message carries the report. Before approving an
automatic tag, read the whole report on the run page (the classify job's
summary): the data diff, every commit and every non-table file since the
last release.

`.github/workflows/regenerate-on-ha-release.yml` polls the
`home-assistant/core` releases API daily and regenerates on a new stable tag
(CalVer, not a prerelease; a dispatched `tag` must be one too). The tag is
resolved to its commit once, core is checked out at that commit, and the
extractor records it as `commit` in `data/snapshot.json`. Betas are skipped.
Every regeneration gets a PR, vocabulary-neutral ones included — without the
committed stamp the poll would re-extract the same release forever.

The regeneration is three jobs, because extracting runs Home Assistant's code
and everything its `requirements.txt` pulls from PyPI, and
stamping runs Go and fetches modules:

- `extract` holds no secret, a read-only token, no persisted credentials and
  no cache. It runs `script/regenerate.sh` with `EXTRACT_ONLY=1` and uploads
  `data/*.json`, nothing else. The extractor fails on any vocabulary it cannot
  read (`ALLOWED_FAILURES` in `script/extract.py` lists accepted gaps; empty).
- `build` runs on a fresh runner from main's own tree, still without a secret.
  `script/take-data.sh` accepts exactly the files of `script/tables.txt` (the
  one list of tables; adding one changes it, `extract.py` and the tests
  together) and checks that `snapshot.json` names the resolved release and
  commit; then `script/stamp.sh`, hadiff and the tests run, and exactly
  `data/`, `gen_vocab.go` and `hacatalog.go` are uploaded.
- `push` runs in the `regen` environment and runs nothing but git and gh: it
  takes those paths by name, commits them to a `regen/ha-<tag>` branch, pushes
  with the token in a one-off header (never in `.git/config`) and opens an
  auto-merge pull request.

A failing run opens or comments on one issue "Regeneration failing": a red
guard stops the pipeline until a human acts. `reproduce.yml` and the tagging
workflow report failures the same way.

Tagging is a second workflow, `tag-on-regen-merge.yml`, running on every push
to main. Its first job, without any secret, goes on only for a squash-merged
`regen/` pull request of the regeneration App, refuses a merge that touched
anything but the generated paths, and computes hadiff's verdict over
**everything since the last release tag** — so a regeneration whose tag was
rejected or superseded rides into the next release with its changes in the
report and in the bump. Only when the verdict is not `none` does the second
job start, in the `release` environment, and wait for the owner's approval
(decisions 11, 17); it pushes the tag with the release App. So a release
happens **only when the catalog actually changed**, the owner is asked only
then, and the stamp merges either way. `release-on-tag.yml` refuses a
tag whose commit is not on main, runs the tagged tree's tests with a read-only
token and creates the GitHub release with `gh`.
The newest waiting run covers every older merge (its diff runs from the last
release): reject the older runs first. Approving an older run while a newer
one waits makes the newer fail, its base moved; then re-run **all** its jobs,
so `classify` recomputes the base — re-running the failed job alone fails
again. A rejected or expired approval opens the "Release
tagging failing" issue; that is expected, and the issue can be closed.

Two GitHub Apps, installed on this repository only (decisions 12, 17):

- the **regeneration App** (variable `REGEN_APP_CLIENT_ID`, secret
  `REGEN_APP_PRIVATE_KEY` in the `regen` environment; contents and
  pull-requests write) pushes `regen/` branches and opens their pull requests;
- the **release App** (variable `RELEASE_APP_CLIENT_ID`, secret
  `RELEASE_APP_PRIVATE_KEY` in the `release` environment only, which is
  restricted to `main` and needs the owner's approval; contents write) pushes
  tags. The tag ruleset lets only it and the owner create `v*` tags.

`GITHUB_TOKEN` cannot do either half: a branch it pushes and a PR it opens
trigger neither `ci.yml` nor `codeql.yml`, so the required checks never report
and auto-merge waits forever; and a tag it pushes does not trigger
`release-on-tag.yml`. No workflow uses a Go cache (regeneration code runs on
main and could seed one), and Dependabot never auto-merges a GitHub Actions or
Docker update here.

`reproduce.yml` re-extracts weekly from the release recorded in
`data/snapshot.json`, without privileges, and fails when a table differs from
what is committed.

Locally, regenerate with `make regenerate-container`: Home Assistant's code
and PyPI packages run in a container with no network during extraction and
nothing of the host's mounted but core (read-only), the extractor and an empty
output directory; the trusted half (`take-data.sh`, `stamp.sh`, tests) runs on
the host. `make regenerate` runs them with your rights and refuses unless
`ALLOW_HOST_REGEN=1` (a throwaway environment only).

## Which model does which work

Set by the owner for the go-fabric family on 2026-10-10 (go-fabric's
`CLAUDE.md`); the review split of 2026-11-08 (go-fabric #456) likewise.
Adopted here on 2026-11-08; re-cut by the owner on 2026-11-15, mirrored from
go-fabric #529 and openccu-loom #1108 (in the owner's words: "Wichtig ist,
dass die Qualität hoch ist, aber Fable gezielt für die Dinge eingesetzt
wird, die es wirklich besser kann"). The bar is unchanged: a statement about
Home Assistant's MQTT discovery vocabulary that lands in this repo is cited
later as fact — a comment that names a caller or a consumer, a docstring
that states what the other side does, a release note — so it comes from the
strongest model. But the strongest model does only the part that needs it:
reading the reference and judging. The writing, the mechanics and the code
review are Opus. The agents in [Sub-Agent Delegation](#sub-agent-delegation)
carry a default model each; the rows below decide when a call overrides it
(`model:` on the Agent tool). Implementation defaults to Opus.

| Work | Model |
| --- | --- |
| **Coordination** of a slice: starting agents, integrating, guards, pull requests, status | **Opus**, in a fresh session per slice (the state is in the notes and the memory, never in a long context) |
| **Planning and decisions:** the slice plan; reviews of design; the decisions put to the owner; whether a rule is data here or hand-ported logic in `go-hamqtt` ([What cannot be generated](#what-cannot-be-generated)); *which* guard gets built and its bite line | **Fable**, as a targeted agent |
| **Reading the reference and judging:** what Home Assistant core does at `SnapshotVersion` — its schemas, platforms and units, and what the extractor must read from them — for `NOTICE.md`, `README.md`, the settled sections of `CLAUDE.md`, a release note and every comment or docstring that names a Home Assistant core schema, platform or unit; the adversarial read of the `hunt` agent | **Fable** gives the verdict with the lines as a short fact note; **Opus** writes the entry or the comment in the file's form; **Fable** reads the finished text once against its note. Every reference statement comes from Fable |
| **Implementation**, also on the extractor (`script/extract.py`, `script/gen/`) whose output every consumer compiles against, the workflows (the regeneration and release workflows with the App key) and the licence boundary (`NOTICE.md`); a meta-schema rule once the pattern exists, a test on the generated vocabulary; the release note and docs; rebases and merge conflicts | **Opus** (the `impl` default; also what fast mode runs on; the paths named here in the coordinating session) — with the Fable read of the next row before it merges where it touches one of those paths or mirrors Home Assistant core |
| **Review** of a slice's pull request | **Opus** does the code review — correctness, concurrency, error paths, tests, the fixed report shape. **Fable** reads on top, bounded: behaviour against Home Assistant core at `SnapshotVersion`, the paths of the row above, and every finding of high or medium severity for confirmation before it reaches an implementer |
| **Citations** | **Opus** checks every range (the file, the lines, the construct the sentence names). **Fable** reads every citation that is the reason for behaviour ("as Home Assistant core does", a source reference comment), every doubtful one and a sample of the rest |
| Work a test or generator checks immediately: `make generate`, `gofumpt` (never `make regenerate`: it runs Home Assistant's code and PyPI packages, so it runs in CI or `make regenerate-container`, not as an agent on the owner's machine); search and first reading of a tree whose result a stronger model or the owner reads again | **Sonnet** (the `guard` default; `impl` with `model: "sonnet"`) |
| Mechanical inventories whose answer is a list the caller can re-grep: which files reference X, which links are dead, which entries lack a counterpart | **Haiku** (`sweep` default) |

Until the owner lifts it, his rule of 2026-11-24 runs every Fable row above on **Opus**; `hunt` is set to
`model: opus` accordingly.

Sonnet never writes a claim about a Home Assistant core schema, platform or
unit into the repo. Opus does not either: it writes what Fable's fact note
states. Haiku returns lists, never verdicts. When in doubt whether a
statement is a reference fact, it is one.

---

## Sub-Agent Delegation

As go-fabric's and openccu-loom's rule (owner, 2026-10-10). The main
conversation coordinates: integration, guards, sub-agent steering, final
verification, and push / pull request / tag. Planning, contract and wire
decisions and guard specifications come from Fable (the planning row of
[Which model does which work](#which-model-does-which-work)) and reach the
coordinator as a plan or a fact note. It still does not own typing.

**Delegate what a gate can prove; keep what only a reader can accept.**
Delegate freely: table cases, fakes, scaffolding, fixture updates, doc and
link cleanups, version bumps across the changelog set, inventories and grep
sweeps. Never delegate to an agent: the extractor's rules (probatio vs voluptuous, the deprecated units), the workflows, the licence boundary (`NOTICE.md`) — those
are implemented in the coordinating session, and the stop conditions of
`impl` under `.claude/agents/` keep them out; *which* guard gets built is
Fable's. Locating is delegable; reading is not.

| Agent | Default model | Use for |
|---|---|---|
| `impl` | Opus | scoped implementation with a stated acceptance command |
| `guard` | Sonnet | tests from a caller-written guard spec, plus the bite proof |
| `sweep` | Haiku | read-only inventories and grep sweeps, high fan-out |
| `hunt` | Fable | adversarial read-only defect hunt, ranked candidates |

Each default is one row of
[Which model does which work](#which-model-does-which-work); a call that
falls into another row passes `model:` on the Agent tool — `impl` with
`model: "sonnet"` for work a generator or formatter checks immediately.

**Size CPU-bound fan-out from the host, never from a constant** — the owner
works from a 4-core box and a 14-core box:

```sh
cores=$(nproc); agents=$(( (cores - 1) / share ))   # share = cores per agent
```

Check the 1-minute load first; if it is at or above the core count, run one
CPU-bound agent and queue the rest. Eight concurrent agents is a practical
ceiling whatever the core count. Every CPU-bound agent must **pin** its share
in the command it runs (`GOMAXPROCS=<share> go test -p <share> ./internal/x/...`, `golangci-lint run --concurrency=<share>`) — handing out a number without
pinning it changes nothing. Read-only agents cost no core worth counting;
6–8 is a practical ceiling there.

Two hard rules: **no sub-agent runs the full gate (`make check`) or a
repo-wide lint** — the full gate runs once, in the main conversation, at the
end of the slice — and **no two writing agents in the same package**
(disjoint file sets, or `isolation: "worktree"`).

Every brief carries five things: the files and public surface plus one style
reference; the acceptance command the agent runs itself; the invariants it
touches; **stop conditions** (new dependency, API or wire change, credential
handling, an ADR-shaped decision — a stop is a successful outcome); and a
report format ≤ 250 words, large artefacts to the scratchpad as a path.

**A report is a claim.** Read the diff, run the gate yourself. For `guard`,
the acceptance artefact is not a green test but the **bite proof**: the named
production line removed, the test observed red with its message, the line
restored, green again.

---

## Token use

Set by the owner on 2026-10-14 ("Wichtig ist mir eine effiziente Nutzung
der Token"), as go-fabric's rule of the same date. A slice costs on
the order of half a million to a million tokens per implementing agent
before the owner's review; the rules below are what keeps that from
doubling.

- **Read slices, not files.** `sed -n a,bp`, `grep -n` with a tight
  pattern and `head`; a whole file only when the task is the file. Never
  re-read what is already in context; cite the earlier read.
- **Delegate first reads.** A source tree's inventory (Home Assistant core, go-hamqtt, this repo)
  is a `sweep` or Sonnet read written to the scratchpad with `file:line`
  for every fact; the owner spot-checks the load-bearing lines and verifies
  every fact about Home Assistant's MQTT discovery vocabulary before it enters a brief or
  `NOTICE.md`, `README.md` or the settled sections of `CLAUDE.md` — the agent's result is a map, never a citation.
- **Logs by their summary.** The gate (`make check`) runs in the
  background with a summary file (one line per gate, `FAIL`/`ok` lines
  only); read the summary, and open a log only on failure, with `grep` for
  the failure markers and the error strings — never `cat`. The same for CI:
  the job log is fetched once to a file and grepped.
- **One turn, every independent call.** Reads, checks and background
  starts that do not depend on each other go out together; a wait is a
  `Monitor` or an `until` loop in the background, not polling by hand.
- **Short artefacts.** A brief names files, decisions and the acceptance
  command, not prose; a report follows the fixed shape of
  [Sub-Agent Delegation](#sub-agent-delegation) (≤ 250 words, large
  artefacts as a scratchpad path); status messages to the owner are short,
  outcome first, in German.
- **Skip what cannot have changed.** No regeneration for a comment change;
  no second gate run for a notes-only commit — say what was skipped and
  why.
- **Edit by script.** Several replacements in several files are one
  scripted call with asserted anchors, not a chain of interactive edits;
  a generated file (`gen_vocab.go`, `data/`) is regenerated, never patched.
- **The strongest model for the part that needs it.** Set by the owner on
  2026-11-15. Fable reads references, judges and plans (the table above);
  it does not coordinate, format, write prose or run mechanics. A Fable
  agent's brief is bounded: the lines to read, the question to answer, a
  fact note back.
- **Few turns in a long session.** A coordinator waits for several agents
  at once and integrates them together; a status message carries new
  information or is not sent; a slice starts in a fresh session.
- **The assistant says when to clear the context.** Set by the owner on
  2026-11-15. It does not wait to be asked: it proposes a fresh session
  when a slice or a pull request is merged; when the context has been
  summarised once and the work that remains is of another kind; or when
  what it still needs fits in a short hand-over and the turns are mostly
  waiting for agents or pipelines. It does NOT propose one while agents of
  the session are running or a decision of the owner is open. The proposal
  comes with the hand-over already written — the state, the open points
  with where each goes, the next step, the lessons — into the memory file
  and the notes (never only into the chat), and with the exact way to go
  on: `/clear`, the model to switch to (`/model`), and the first message
  to send, which names the files to read.
- **The pipeline's guards before the pull request, not after.** The local
  guard set is `make check` (the `test` job of `.github/workflows/ci.yml`
  and the `lint` job's vet, gofumpt and golangci-lint) and `make generate`
  leaving `gen_vocab.go` unchanged (the `lint` job's codegen check). A red
  pipeline costs a round of coordinator turns.
- **Agents read what the brief names.** An implementing agent gets the
  file list and the pinned sources in the brief, reads those, and reports
  in the fixed shape; it does not survey the tree. One agent per brief;
  two agents only on disjoint paths, at most one Opus agent at a time.
- **Push, pull request and tag are the session's own calls.** An
  implementing agent works locally — branch, commits, guards — and
  reports; the owner's session reads the diff, runs the gate, pushes,
  opens the pull request and tags the merge commit; the owner merges. A
  delegated push, pull request or tag is refused by the auto-mode
  classifier ("Create Public Surface", 2026-11-07), and the review in
  [Which model does which work](#which-model-does-which-work) sits
  between the agent's report and the push anyway.

---

## Conventions

- Every `.go` file starts with:
  ```go
  // SPDX-License-Identifier: MIT
  // Copyright (C) 2026 The go-ha-catalog Authors.
  ```
  A file with a portion of another project names it on the second line;
  `docs/provenance.md` has the rules, `script/headercheck` the check.
- gofumpt; `golangci-lint` v2 with the shared config copied from go-mqtt.
- Tests are table-free, stdlib-only, whitebox, and each pins *a fact*, not an
  implementation. Prefer a test that fails loudly on a stale generation over
  one that restates what the code does.
- Licensing is split: code MIT, extracted data Apache-2.0 from Home Assistant.
  See `NOTICE.md` before moving or redistributing anything under `data/`.
