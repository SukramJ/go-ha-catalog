# Resilience audit profile

What a resilience audit of this module starts from. It is the input of the
owner's `resilience-audit` method, which several repositories share and which is
kept outside this one. It never names an open finding.

**go-ha-catalog has no state and no runtime events.** It is a data module:
tables and constants that are compiled into the program of a consumer. It
writes no file, opens no connection, starts no goroutine and asks the host to
keep nothing. So there is nothing to back up, to lose in a crash or to repair.
What is left is the lift of a consumer onto a new version.

## What a user would lose

Nothing of their own. A wrong or missing table makes a consumer publish an
entity that Home Assistant refuses or shows differently.

## State

None. Decoded tables are held in memory, each decoded once at the first call
(`table.get` in `hacatalog.go`); every call returns a copy.

## Supported upgrades

| From | To | Way back | Where it is promised |
| --- | --- | --- | --- |
| Any tag since v0.1.0 | a later one | the former version in the consumer's `go.mod` | a breaking catalog change raises the minor version, any other the patch; each API break has a migration note (README, "Versioning"; `CHANGELOG.md`) |

`SnapshotVersion` names the Home Assistant release of the data. Which Home
Assistant versions of a user a snapshot fits: not stated.

## Decided by the owner

Decided on 2027-01-01. Where a table on this page says "not stated" on one of these
points, the documentation does not state it yet and this decision counts.

- **Upgrade:** from every release. Versions may be skipped. A step by hand is allowed
  where the documentation names it, for example a renamed option.
- **Way back:** only with a copy made before the update. An older release must not
  silently damage newer data. Ways back that are already documented stay valid.
- **Power cut, full disk, missing peer:** what was confirmed stays, files stay
  readable, and the service goes on without a person or a restart. A library
  must make this possible for its host.

## Dependencies

None at run time. New data comes from a daily workflow; while it fails, the
last release stays in use and an issue is opened (`CLAUDE.md`, "Versioning and
release").

## Promises

| Event | What the documentation promises | Where |
| --- | --- | --- |
| A table that cannot be read or decoded | the `Load…` function returns an error, at every call | `table.get` in `hacatalog.go` |
| Several libraries of one process use a table | each call gives its own copy | package comment in `hacatalog.go` |

## Growth

Each table once in memory, plus the copies the callers keep.

## Checks that already run

| Check | Covers | Does not cover |
| --- | --- | --- |
| `TestSnapshotCarriesEveryTable`, `TestEveryTableDecodesWithoutLoss` | every table is there and fits its Go type | |
| `TestLoadResultsShareNothing` | no result shares memory with another | |
| `hadiff` in the release workflow | what a new snapshot removes or tightens | what a consumer has stored or published under the old one |
| Workflow `reproduce.yml`, weekly | the data can be made again from the release it names | |

## Accepted by decision

| Limit | Where it is recorded |
| --- | --- |
| A breaking change is a minor version in v0; consumers leave the module out of automatic merges | README, "Versioning" |

## Slices

| # | Slice (event, process) | Files | Catalogue topics | Last audit |
| --- | --- | --- | --- | --- |
| 1 | A consumer is lifted onto a new snapshot | `hacatalog.go`, `gen_vocab.go`, `data/`, `script/hadiff/` | A | 2027-01-01, on 2085308 |
