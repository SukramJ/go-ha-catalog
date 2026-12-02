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

## Lift wave (2026-12-01 – 2026-12-02, done)

All ten consumers pin v0.5.0: go-hamqtt and go-hamapping in their own
reviews, go-ha2fabric in L1a (#89 `7fd99bc`), the six bridges in L2
(daikin #119 `5450e73`, homeconnect #85 `1fca2bf`, keba #19 `8ba7e4e`, mtec
#99 `5ffc6c8`, unifi #64 `7041d0e`, zendure #87 `2977529`), openccu-loom in
L3 (#1208 `5331aff3`). No consumer needed a code change for the catalog;
the go-hamqtt api-155 check (device classes loaded once) holds in
go-homeconnect2mqtt (`sync.OnceValue`) and openccu-loom (`sync.Once`).

Releases of the wave, each on the owner's go: go-ha2fabric 0.8.0 (#91
`6c5788d`), go-daikin2mqtt v0.19.0 (#120 `d2e55f5`), go-homeconnect2mqtt
v0.21.0 (#86 `7fa0d8b`), go-keba2mqtt v0.5.0 (#20 `dd3260c`), go-mtec2mqtt
v4.2.0 (#100 `24cf1c9`), go-unifi2mqtt v3.2.0 (#65 `cf02801`),
go-zendure2mqtt v0.17.0 (#88 `ddcb289`). openccu-loom is merged and not
released (owner, 2026-12-02).
