# Security audit profile

What a security audit of this library starts from. It is the input of the
owner's `security-audit` method, which several repositories share and which is
kept outside this one. The page describes structure, assumptions and decisions.
It never names an open finding.
Report a vulnerability as [SECURITY.md](../../SECURITY.md) says; its scope is
not repeated here.

go-ha-catalog is a data artifact: tables extracted from Home Assistant, embedded
in a Go module. It takes no input at run time. What can go wrong is delivery:
the extraction runs Home Assistant's code and its Python requirements in a
pipeline that ends in a release every consumer pins.

## What is worth protecting

1. **The release.** Its tags are compiled into openccu-loom, go-hamqtt,
   go-hamapping and every `go-*2mqtt` bridge.
2. **The keys of the two GitHub Apps** that push a regeneration and a tag.
3. **The tables.** A wrong value makes a consumer publish what Home Assistant
   refuses.

## Attackers

| Attacker | Has | In scope |
| --- | --- | --- |
| Compromised Python package or Home Assistant release | code execution in the `extract` job | yes, the reference attacker |
| Author of a pull request from a fork | a workflow run without secrets | yes |
| Compromised action or tool of the pipeline | code execution in the job that uses it | yes |
| Consumer | read access to the embedded tables | no |

## Entry points

| Entry point | Default | Protection | Code |
| --- | --- | --- | --- |
| Extraction, daily and on demand | on | runs without a write token; the result crosses as an artifact and is checked for exactly the expected files | `extract`, `build` in `.github/workflows/regenerate-on-ha-release.yml`, `script/take-data.sh`, `script/stamp.sh` |
| Pull request of a regeneration | on, merges by itself when the checks pass | App token in the `regen` environment; only generated paths; digest of the built tree | `push` in the same file |
| Tag of a merged regeneration | on | owner's approval of the `release` environment; judged by the last release's tools | `.github/workflows/tag-on-regen-merge.yml` |
| Tag pushed by hand | maintainers | tag rules of the repository; only a commit on `main` | `.github/workflows/release-on-tag.yml` |
| Dependency updates | on | Go modules only, patch and minor, checks required; the owner merges updates of actions | `.github/workflows/dependabot-auto-merge.yml` |
| Accessors of the module | on | fixed names in an embedded file system, copies handed out | `hacatalog.go` |

## Outbound connections

| To | Trust | Code |
| --- | --- | --- |
| GitHub, home-assistant/core at a resolved commit | the release and its tag | `resolve` in `regenerate-on-ha-release.yml` |
| PyPI, through Home Assistant's `requirements.txt` | versions pinned upstream, no hashes | `script/regenerate.sh`, `script/regenerate-container.sh` |

## Expected from libraries

None; `go.mod` has no `require` block.

## Expected by consumers

- Embedded data only, no input at run time.
- A caller cannot change a table another caller reads.

## Checks that already run

| Check | Covers | Does not cover |
| --- | --- | --- |
| `reproduce.yml`, weekly | the committed tables equal a fresh extraction | a compromise that is still upstream |
| `script/hadiff` | removed or changed vocabulary | whether an added value is true |
| Fuzzing in CI | the generator on hostile vocabulary | |
| CodeQL for Go, Python and actions | data flow | |

## Accepted by decision

| Decision | Where it is recorded |
| --- | --- |
| Home Assistant's code runs in the pipeline, separated from every write token | `CLAUDE.md`, "Versioning and release" |
| A regeneration merges without a review; the owner approves the tag | `CLAUDE.md`, "Versioning and release" |

## Slices

The topic letters are those of the method's catalogue: F injection, I secrets, K
supply chain.

| # | Slice | Files | Topics | Last audit |
| --- | --- | --- | --- | --- |
| 1 | Pipeline and scripts | `.github/`, `script/`, `Makefile` | F, I, K | 2026-12-30, `2d401c3` |
| 2 | The module | `hacatalog.go`, `gen_vocab.go`, shape of `data/` | J | 2026-12-30, `2d401c3` |
