# Changelog

All notable changes to this module are recorded here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/); the module is
versioned [SemVer](https://semver.org/) and held in v0, so a breaking change
bumps the minor (see `README.md`, "Versioning"). `SnapshotVersion` names the
Home Assistant release a version carries. Releases up to v0.4.0 are described
only in their GitHub release notes.

Every breaking change carries a **Migration** note.

## [Unreleased]

## [0.6.3] - 2027-01-01

### Added

- `SECURITY.md`: how to report a vulnerability privately, and the scope.

### Changed

- `script/hadiff` rates as breaking, and names, the first constraint on a class
  that had none (units, state classes) and a changed feature bit, abbreviation
  or unit rewrite. Both passed as additive. The next release is therefore cut by
  hand (`CLAUDE.md`, "Versioning and release").

## [0.6.2] - 2026-12-24

### Changed

- The heads of the files name "The go-ha-catalog Authors" (`AUTHORS`), and
  the work a file has portions of; `NOTICE.md` lists the works;
  `docs/provenance.md` has the rules and `script/headercheck` checks them.
- Home Assistant 2026.12.3: `SnapshotVersion` and `SnapshotRef` are `2026.12.3`
  (were `2026.12.2`); the vocabulary is the same.
- `script/regenerate.sh` accepts a core export outside any git tree; it stopped
  there before it read the version.

## [0.6.1] - 2026-12-13

### Changed

- Home Assistant 2026.12.2: `SnapshotVersion` and `SnapshotRef` are
  `2026.12.2` (were `2026.12.0`). 2026.12.1 and 2026.12.2 changed no
  vocabulary: the generated constants and `data/` tables are the same as in
  v0.6.0.
- Go 1.27.5 (`go.mod`).

## [0.6.0] - 2026-12-04

### Changed (breaking)

- Home Assistant 2026.12.0. `MediaPlayerStateStandby` (`"standby"`) is
  removed with the `standby` member of the `media_player_state` list in
  `enums.json`. **Migration:** drop the identifier.

## [0.5.0] - 2026-11-29

### Changed (breaking)

- `Platforms` is a function, `Platforms() []Platform`, returning a new slice
  on every call; it was an exported variable any importer could overwrite for
  the whole process. **Migration:** replace `hacatalog.Platforms` with
  `hacatalog.Platforms()`.
- Every `Load*` accessor returns a deep copy of the cached table, so the
  caller owns the result; the maps and slices were shared before, and one
  library's write reached every other user of the module in the process.
  **Migration:** none for readers. A caller that loaded per lookup on a hot
  path now pays a copy per call: load once and keep the result.
- `SensorDeviceClassPm4` and `NumberDeviceClassPm4` are renamed
  `SensorDeviceClassPM4` and `NumberDeviceClassPM4`, like `PM1`, `PM10` and
  `PM25`. The wire value `"pm4"` is unchanged. **Migration:** rename the
  identifiers.
- `script/gen` and the stamp test accept only a stable Home Assistant CalVer
  (`2026.10.4`) and a ref of at most 64 characters, as `script/extract.py`
  and `script/stamp.sh` already did; beta, rc and dev stamps are refused.
  **Migration:** none for consumers; the module only ever shipped stable
  versions. (Corrected 2026-12-24: it said "stamps"; the `SnapshotRef` of
  v0.1.0 to v0.2.1 counts from a beta tag, `2026.9.0b9-31-g76ca483aec0`.)
- "No unit" is a member of the unit lists, spelled `""`:
  `Relations.NumberDeviceClassUnits` has `aqi` and `ph` as `[""]` (was `[]`,
  which read as "nothing listed" and now means "unitless only") and
  `power_factor` as `["", "%"]`; `Units.Converters["unitless"]` gains `""`.
  A consumer iterating the units meets an empty string it did not before.
  hadiff calls this breaking. **Migration:** treat `""` as "no unit" (Home
  Assistant's `None`).
- The schema tables carry Home Assistant's `Exclusive`/`Inclusive` groups:
  `SchemaKey.Exclusive`/`Inclusive` are filled where Home Assistant declares one (every entity platform) and on the
  common entity and device-discovery schemas. hadiff calls the appearing
  groups breaking. **Migration:** none for a reader that ignores the fields;
  a validator built on the tables now refuses what Home Assistant refuses.

### Added

- `MQTT.EntityPlatforms` (core's `ENTITY_PLATFORMS`: the whitelist for a
  child device's components from Home Assistant 2026.11),
  `MQTT.BundleDeviceInfoSchema` (a bundle's `device` block, stricter than the
  per-entity `DeviceInfoSchema` from 2026.11), `MQTT.ChildDeviceDiscoverySchema`
  (one element of a bundle's `child_devices`), and the one-of rules
  `MQTT.DeviceDiscoveryRequiredOneOf` (`components` or `child_devices`, from
  2026.11) and `MQTT.DeviceInfoRequiredOneOf` (`identifiers` or
  `connections`): each inner list names keys of which Home Assistant
  requires at least one, none of them `Required` on its own.
- `SchemaKey.Exclusive` and `SchemaKey.Inclusive`: the key's group under
  Home Assistant's `Exclusive` (at most one key of the group) and
  `Inclusive` (all keys of the group or none) markers, which the schema
  tables dropped — every key was reported merely optional.
- `Icon.StateAttributes`: the per-attribute icons (`fan_mode`,
  `hvac_action`, …) of a domain's default entry, which `icons.json` carried
  and `LoadIcons` dropped.
- hadiff reports a `changed_data` list in its JSON (and a "tightened data
  facts" section in its text) and calls the release breaking for a
  constraint tightened on something that existed: a key added as required,
  an `allowed` list appearing, a changed `type` or `discriminator`, an
  `exclusive`/`inclusive` group appearing or changing, a `*required_one_of`
  list appearing or changing. A vanished constraint (`allowed`, `type`, a
  group, a `*required_one_of` list gone or emptied), an empty
  `*required_one_of` list and the first keys of an object that recorded none
  are additive.
- hadiff calls a release breaking when a generated constant changes its
  value or a data fact disappears (a table key, a list member, a table file,
  a `required` flip), listed in `removed_data`.

### Fixed

- The list validators' whitelists are extracted: `SchemaKey.Allowed` is set
  on `alarm_control_panel`'s and `vacuum`'s `supported_features` and on
  `light`'s json-schema `supported_color_modes`, which were reported as
  unconstrained lists. hadiff calls the appearing whitelists breaking.
  **Migration:** none for a reader; a validator built on the tables refuses
  a value outside the list, as Home Assistant does.
- `infrared`'s `Discriminator` is `"schema"`, the key Home Assistant
  dispatches on; it was `"device_class"`, a key neither variant has. hadiff
  calls this breaking. **Migration:** select an infrared variant by the
  payload's `schema`.
- `script/gen` fails on a vocabulary in `enums.json` that
  `script/internal/vocab` does not list, instead of shipping it without a Go
  type; it already failed on a missing one and on two values mapping to one
  identifier.
- The `AmbiguousUnits` documentation cites the MQTT rewrite that makes the
  legacy micro sign an advisory, not a refusal.
