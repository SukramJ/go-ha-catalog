# NOTICE

This repository ships two kinds of files governed by two different licenses.
Please respect both when redistributing.

## 1. Original code (MIT License)

The code written for this repository is under the [MIT License](./LICENSE):

- `hacatalog.go` — the embed, the accessors, the table types
- `script/extract.py` — the two-stage extractor
- `script/gen/` — the Go vocabulary generator
- `script/hadiff/` — the release classifier
- `script/internal/vocab/` — the vocabulary naming shared by both
- `script/regenerate.sh`, `script/regenerate-container.sh`,
  `script/Dockerfile.regen`, `script/take-data.sh`, `script/stamp.sh`,
  `script/next-version.sh`, `script/tables.txt`
- the `*_test.go` files and the fuzz corpora under `testdata/`; a test with
  values of Home Assistant Core names it in its head
- the Makefile, workflows and repository configuration

## 2. Extracted vocabulary (Apache License 2.0)

The files under `data/`, and the constants generated from them into
`gen_vocab.go`, are derived from
[Home Assistant Core](https://github.com/home-assistant/core), which is
licensed under the [Apache License 2.0](https://www.apache.org/licenses/LICENSE-2.0).

Specifically:

| File | Derived from |
| --- | --- |
| `data/device_classes.json` | `homeassistant/generated/device_classes.json` |
| `data/sensor.json` | `homeassistant/generated/sensor.json` |
| `data/icons.json` | `homeassistant/components/*/icons.json` |
| `data/enums.json` | selected `StrEnum` vocabularies across `homeassistant/components/*` and `homeassistant/const.py` |
| `data/features.json` | the `*EntityFeature` `IntFlag` declarations |
| `data/units.json` | `homeassistant/const.py` (`UnitOf*`) and `homeassistant/util/unit_conversion.py` |
| `data/relations.json` | `homeassistant/components/{sensor,number}/const.py` |
| `data/mqtt.json` | `homeassistant/components/mqtt/` (`abbreviations.py`, `schemas.py`, `const.py`, `light/schema_*.py`, the feature strings of `vacuum.py`, and each platform's `DISCOVERY_SCHEMA` with the validators it names) |

`gen_vocab.go` is a mechanical transcription of `data/enums.json` and the
platform list into Go identifiers, so it carries the same provenance.

The extraction takes names, enumerations, defaults, schema structure, the
abbreviation tables and the icons of the entity components; `sensor.json` and
`device_classes.json` are Core's generated files with their content unchanged.
There are no descriptions or translated texts among them.

`data/snapshot.json`, and the `SnapshotVersion` / `SnapshotRef` constants,
record exactly which Home Assistant release a given catalog was derived from.

## Works with portions in this tree

### Home Assistant Core — Apache-2.0

Home Assistant Core, Copyright The Home Assistant Authors, Apache-2.0
([text](licenses/Apache-2.0.txt)).

- Source: <https://github.com/home-assistant/core>, read at the version in `data/snapshot.json`. Its
  licence file names no holder; its `pyproject.toml` names the authors.
- Portions: `data/` except `snapshot.json`, `gen_vocab.go`, and values and
  cases in tests; the table above says from which file.

[docs/provenance.md](docs/provenance.md) states the rules for what a file says of
its origin.

## Trademarks

"Home Assistant" is a trademark of the Open Home Foundation. This project is
not affiliated with or endorsed by the Open Home Foundation or the Home
Assistant project.
