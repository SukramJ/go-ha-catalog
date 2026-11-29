# Phase 2 — register (go-ha-catalog)

Convergence: run 1 found a medium (CR-P2-sup-01), run 2 a medium (CR-P2-sup-30),
run 3 none — phase 2 has converged (`phase-2-run3.md`). Reports, held rows
(published with their fixes) and verifications are beside this file.

| ID | Status |
| --- | --- |
| CR-P2-sup-01 | fixed `eb276aa` (stamp-only hacatalog.go in push and classify, tree digest, full report), completed by `3cda859`, `b3a453f` |
| CR-P2-sup-02 | fixed by the owner's settings run (`held/phase-2-settings.sh`: creation-only bypass in its own ruleset) |
| CR-P2-sup-03 | fixed `eb276aa` |
| CR-P2-sup-04 | fixed `eb276aa` |
| CR-P2-sup-05 | fixed `eb276aa` |
| CR-P2-sup-06 | accepted: a rejected or expired approval opening the issue is intended and documented (CLAUDE.md, `1614530`) |
| CR-P2-sup-07 | fixed `eb276aa` |
| CR-P2-sup-08 | fixed `eb276aa` |
| CR-P2-sup-09 | accepted: govulncheck stays a non-required check — a stdlib advisory published overnight would otherwise block every regeneration; it runs on every push and weekly and is red where seen |
| CR-P2-gen-10 | fixed `eb276aa` |
| CR-P2-gen-11 | fixed (`phase-2-fix-go.md`) |
| CR-P2-gen-12 | fixed (`phase-2-fix-go.md`) |
| CR-P2-doc-13 | fixed (`phase-2-fix-go.md`) |
| CR-P2-doc-14 | fixed (`phase-2-fix-go.md`) |
| CR-P2-doc-15 | fixed (`phase-2-fix-go.md`) |
| CR-P2-doc-16 | fixed (`phase-2-fix-go.md`) |
| CR-P2-sup-30 | fixed `3cda859` |
| CR-P2-sup-31 | fixed `3cda859` |
| CR-P2-sup-32 | fixed `3cda859` |
| CR-P2-sup-33 | fixed `3cda859` |
| CR-P2-sup-34 | fixed `3cda859` |
| CR-P2-sup-35 | fixed `3cda859` |
| CR-P2-sup-36 | fixed `3cda859` |
| CR-P2-doc-37 | fixed `3cda859` |
| CR-P2-sup-51 | fixed `b3a453f` |
| CR-P2-sup-50 | fixed `b3a453f` |
| CR-P2-sup-52 | fixed `b3a453f` |
| CR-P2-sup-53 | fixed `b3a453f` |
| CR-P2-sup-54 | fixed `b3a453f` |
| CR-P2-sup-55 | fixed `b3a453f` |
| CR-P2-doc-57 | fixed `b3a453f` |
| CR-P2-sup-58 | fixed `b3a453f` |

The review's release, `v0.5.0`, is cut by hand after the 2026.11.3 catch-up
merges: the release tools changed in this review, so the automatic classify
refuses it by design (CLAUDE.md, "Versioning and release").
