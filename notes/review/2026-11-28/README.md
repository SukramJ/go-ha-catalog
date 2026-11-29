# Whole-codebase review, November 2026

Owner decision 2026-11-28: the five libraries under `sukramj.dev`
(go-ha-catalog, go-modbus, go-mqtt, go-hamqtt, go-hamapping) get a review
modelled on go-fabric's Review II (`go-fabric/notes/review/2026-11-13/`) as
go-fabric-ui and go-ha2fabric adapted it. Goal: every weakness found and
eliminated, over every aspect. This repository goes first, together with
go-modbus (decision 2, bottom-up).

go-ha-catalog is a data artefact: Home Assistant's MQTT-discovery vocabulary
as an embedded Go module, regenerated from `home-assistant/core` by an
unattended daily workflow that opens, auto-merges and tags its own pull
requests. The hand-written Go is small (`hacatalog.go`, `script/gen`,
`script/hadiff`); the weight of this review is the pipeline that turns
Home Assistant's source into the data eleven modules pin, and the
correctness of that data.

This file is the plan. It holds no finding. Every statement about the code
carries a `file:line` read at the baseline; every size is an estimate and
says so.

## Pins and baseline

| Pin | Value | Source |
| --- | --- | --- |
| Baseline HEAD | `af2e23bc48423d3398403ef9c03ec3a4fbfe5283` (origin/main after #27, 2026-11-28) | `git rev-parse origin/main` after `git fetch` |
| Review branch | `review/p0`, worktree `../go-ha-catalog-review` | — |
| Version | `v0.4.0` (latest tag) | `git describe --tags` |
| Home Assistant snapshot | `2026.10.4` (`SnapshotVersion`, `SnapshotRef`) | `hacatalog.go:33`, `:38` |
| Go | `1.27.4`; no `require` block (decision of the repository) | `go.mod` |
| Consumers | go-hamqtt, go-hamapping, go-ha2fabric, openccu-loom, go-mtec2mqtt, go-daikin2mqtt, go-keba2mqtt, go-homeconnect2mqtt, go-zendure2mqtt, go-unifi2mqtt (all at `v0.4.0`) | `grep` over the sibling `go.mod` files |

Reviewers read Home Assistant core as a `git archive` export of the tag
`2026.10.4`, never a sibling checkout's working tree.

## Owner decisions

`decisions.md` carries them: rows 1–8 are the family decisions of
2026-11-28, the same in all five repositories.

| Decision | Choice |
| --- | --- |
| Cut | **Compact, three phases** (decision 1): 0 basis, 1 full pass, 2 convergence |
| Order | go-ha-catalog and go-modbus first, then go-mqtt, go-hamqtt, go-hamapping (decision 2); the go-fabric-server audit after all five (decision 5) |
| Releases | **One tag at the end** of this repository's review (decision 3); then one consumer lift wave |
| API | **Breaks allowed** with a `CHANGELOG.md` line and a migration note (decision 4) |
| Trust | **The caller trusted, the peer not** (decision 6): here Home Assistant's source at a release tag is data, the regeneration pipeline is the attack surface |
| Process | As go-ha2fabric (decision 7): Opus for every role, at most five agents for review and verification, at most two implementers, no sub-agents in implementer briefs, one fresh session per phase, one fix pull request per phase, open security items held back, owner questions as a wizard |

## What is in this directory, and what is not

The plan (this file), the owner's decisions (`decisions.md`), the threat
model (`threat-model.md`, phase 0), the dispositions of every finding
(`phase-<N>-register.md`) and the working reports
(`phase-<N>-<unit>.md`). Inventories go to
`notes/reads/read-review-p<N>-<unit>.md`.

A report that mentions a security item still open is not committed until the
pull request that fixes it. Meanwhile held files live in `held/` of the review
worktree, untracked and listed in `.git/info/exclude`.

## The tree the phases are sized from

Measured at the baseline with `git ls-files | xargs wc -l`.

| Area | Lines | Read by |
| --- | --- | --- |
| `hacatalog.go` (embed, `Load*` accessors, table types) | 262 | phase 1 G |
| `gen_vocab.go` (generated: 28 string types) | 1 202 | phase 1 G (against `script/gen` and `data/enums.json`) |
| `data/*.json` (generated, 10 files) | 10 700 (about) | phase 1 G (sample against core at the pin) |
| `script/extract.py` (two-stage extractor, imports `homeassistant`) | 598 | phase 1 S and G |
| `script/regenerate.sh`, `script/next-version.sh` | 124 | phase 1 S |
| `script/gen/main.go`, `script/hadiff/main.go` (+ test) | 585 | phase 1 G |
| `hacatalog_test.go` | 401 | phase 1 G |
| `.github/workflows/` (5), `dependabot.yml`, `Makefile`, `.golangci.yaml` | 750 (about) | phase 1 S |
| `README.md`, `CLAUDE.md`, `NOTICE.md`, `.claude/agents/*` | 500 (about) | phase 1 G |

Facts the cut rests on, read at the baseline:

- **Unattended release path.** `regenerate-on-ha-release.yml` runs daily
  (`:23`) and on dispatch with a free `tag` input (`:24`, `:64-66`); it
  checks out this repository with `secrets.RELEASE_PAT` (`:57-60`), checks
  out `home-assistant/core` at the resolved tag (`:89-96`), runs
  `script/regenerate.sh` (`:120`), which `pip install`s core's
  `requirements.txt` into a venv and imports `homeassistant`
  (`script/regenerate.sh:35-40`), then pushes a `regen/` branch and arms
  auto-merge with the PAT (`:148-220`). `tag-on-regen-merge.yml` tags a merged
  `regen/` pull request with the PAT (`:22-49`, `:128-129`), which triggers
  `release-on-tag.yml`.
- **Dependabot.** `dependabot-auto-merge.yml` runs on `pull_request_target`
  with `contents: write` and arms auto-merge for every non-major update.
- **Tools.** `make setup` installs gofumpt and golangci-lint `@latest`
  (`Makefile`, target `setup`); CI pins `v0.11.0` and `v2.14.0`
  (`ci.yml`, lint job).
- **API.** `Load*` decode lazily once per table (`hacatalog.go:197-262`);
  `ReadFile`/`ReadDir`/`FS` expose the embedded files (`:49-59`).
- **Generated code.** CI regenerates `gen_vocab.go` and fails when stale
  (`ci.yml`, lint job); `data/` has no such check in CI (only the
  regeneration workflow writes it).
- **Fuzz.** No fuzz target in the repository at the baseline.

## Phases

| Phase | Content |
| --- | --- |
| 0 Basis | Pin the baseline (above). Mechanical evidence, each with HEAD and a summary line: `make check`, `make test-cover` plus an error-path reading, `govulncheck ./...`, `GOARCH=386 go test ./...`, `make generate` reproducible (no diff), `make regenerate` at the pinned core tag reproduces `data/` byte for byte (where the machine allows; else stated as skipped and moved to CI evidence). Fuzz: standing targets for the decode paths a consumer can reach (`Load*` over a modified `fs.FS` is not reachable — say so if no target is worth having). The threat model, new (`threat-model.md`): the regeneration pipeline (secrets present while third-party code runs, dispatch inputs, branch and tag automation, auto-merge without review), Dependabot on `pull_request_target`, the release workflow, the data's integrity from core to consumer |
| 1 Full pass | Every hand-written file plus the pipeline, adversarial and supply chain in one phase (units below) |
| 2 Convergence | A full-cut run over the HEAD of the day with the delta since the last phase, repeated until one yields no new high or medium; then the release (decision 3) |

### Phase 1 units

| Unit | Files | Model |
| --- | --- | --- |
| S, the pipeline | `.github/workflows/*`, `.github/dependabot.yml`, `script/regenerate.sh`, `script/next-version.sh`, `script/extract.py` (what it executes, not what it extracts), `Makefile`, repository settings read by `gh api` (rulesets, required checks, environments, secret scanning) | Opus |
| G, the data and the API | `hacatalog.go`, `script/gen`, `script/hadiff`, `script/extract.py` (what it extracts: each table against core at `2026.10.4`, the two traps of `CLAUDE.md`), `gen_vocab.go`, `data/` (sample per table, every table at least once), `hacatalog_test.go`, the docs | Opus |
| verifier | every high and medium; a sample of the lows (about one in five per unit, at least two) | Opus |

go-modbus runs its phase 1 in the same session; the five-agent cap counts
both repositories together.

## Aspects

Supply chain and release automation · secrets and tokens in workflows ·
data correctness against Home Assistant at the pin · generator determinism ·
API and the consumers' needs (ADR 0070's "data, not policy") · concurrency
of the lazy decode · tests and guards · docs against code.

## Method per phase

As go-ha2fabric's plan, "Method per phase": map (script, a map never a
citation) → review (findings into `phase-<N>-<unit>.md`: ID, severity,
`file:line`, claim, reference line, proposed fix; measured and inferred
apart) → verify (one verifier; highs and mediums re-read and refuted or
confirmed; a low or note verified by its fix's red regression test, plus a
sample) → fix (branch `review/p<N>`, red test first where code is involved,
at most two implementers on disjoint paths, one standing guard per defect
class, `make check` before the pull request, one pull request per phase).
Repository settings changes go to the owner as exact `gh api` calls before
they run. This repository's `CLAUDE.md` is stricter than decision 7 and
wins: fixes to the workflows, the extractor's rules and `NOTICE.md` are made
in the coordinating session, never by an agent; at most one Opus implementer
at a time. Decisions go to the owner as a wizard, the recommendation first.

## Agents per phase (estimates)

| Phase | Review and verification | Fix wave |
| --- | --- | --- |
| 0 | 1 evidence and fuzz, 1 threat model, 1 verifier (Opus) | ≤ 2 |
| 1 | S, G, verifier (Opus) | ≤ 2 |
| 2 | 1 full-cut reader, 1 verifier per run (Opus) | ≤ 2 |

## Finding IDs

`CR-P<N>-<theme>-<nn>`. Themes:

| Theme | Covers |
| --- | --- |
| `sup` | workflows, tokens, Dependabot, release, tags, repository settings |
| `gen` | the extractor, the generator, `hadiff`: determinism, silent drops |
| `data` | a table that does not match Home Assistant at the pin |
| `api` | the exported surface, the lazy decode, ADR 0070's boundary |
| `conc` | the `sync.Once` tables, shared returned maps |
| `test` | tests and guards |
| `doc` | docs against code |
| `cite` | a citation of core that does not hold at its pin |

Status: open / fixed (#PR) / struck (reason) / accepted (decision number,
and where it is documented) / upstream (issue elsewhere).

## Done

Every finding down to note has one of the closing statuses; every defect
class found has one standing guard in `make check` or a workflow; a
convergence run yields no new high or medium; held rows are published with
the pull request that carries their fix; the release is tagged (decision 3)
and the consumer lift wave is planned.

## Open questions for the owner

None open. Decided on 2026-11-28 as decisions 1–8 (`decisions.md`).
