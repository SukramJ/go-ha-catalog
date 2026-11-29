# Phase 1 — unit G, the data and the API (go-ha-catalog)

- **Code:** branch `review/p1` at `91c578b667a7ef30a452a912126520c769cfc92b`
  (origin/main after phase 0, #31); read-only, no tracked file changed,
  nothing committed. HEAD unchanged before and after.
- **Date:** 2026-11-29. Reviewer: phase-1 unit G (Opus), no sub-agents.
- **Home Assistant core:** `git archive` exports of `2026.10.4` (the pin,
  `SnapshotVersion`, commit `357cae5c`) and `2026.11.3` (the stalled catch-up
  target) in the session scratchpad; no sibling working tree read. All core
  citations below are `<tag>:<path relative to homeassistant/>:<line>`.
- **Scope:** full cut of `hacatalog.go`, `script/gen/*`, `script/hadiff/*`,
  `script/internal/vocab/*`, `script/extract.py` (what it extracts), `gen_vocab.go`,
  `data/*.json` (every table against core at the pin), every test, `README.md`,
  `CLAUDE.md`, `NOTICE.md`, `CHANGELOG.md` (absent), `.claude/agents/*`; plus
  decision 14 (the 2026.11 stall).
- **Marks:** **M** measured (line read at the tag or at HEAD, command run),
  **I** inferred. Phase-0 rows are not re-reported; an incomplete phase-0 fix
  carries a new ID that names the old one.

## Commands run

| Command | Result |
| --- | --- |
| `GOMAXPROCS=1 go test -p 1 -count=1 . ./script/...` | all four packages `ok` |
| `make generate` in a `git archive HEAD` copy (scratchpad), then `diff -r` against the worktree | `wrote gen_vocab.go (48885 bytes)`; **no difference** — generator deterministic, `gen_vocab.go` is a function of `data/` |
| Stage 0 tables compared in Python with core's own files at `2026.10.4` | `data/device_classes.json`, `data/sensor.json`, `data/icons.json` **equal** to `generated/device_classes.json`, `generated/sensor.json` and the `entity_component` blocks of `components/*/icons.json` |
| AST read of all 27 `ENUM_TARGETS` and 16 `FEATURE_TARGETS` classes at both tags (`g-scripts/enums_ast.py`, scratchpad) | members identical at both tags; every target symbol resolvable at both tags |
| Abbreviation tables at the pin (AST) vs `data/mqtt.json` | `ABBREVIATIONS` 275, `DEVICE_ABBREVIATIONS` 11, `ORIGIN_ABBREVIATIONS` 3 — equal |
| Probe module (`g-probe`, scratchpad, `replace` to the worktree, `GOPROXY=off`) | see conc-53 and data-51 |
| `script/extract.py` against `2026.11.3` | **not run**: needs `pip install -r requirements.txt` (network) and an import of core; decided by reading |

## Findings

| ID | Severity | Status | Finding |
| --- | --- | --- | --- |
| CR-P1-data-50 | **medium** | open | **The infrared discriminator is wrong in the data, and a test pins it.** `script/extract.py:443-444` returns the hard-coded discriminator `"device_class"` for every platform with a `DISCOVERY_SCHEMA_MAPPING`; `data/mqtt.json` therefore says `platforms.infrared.discriminator = "device_class"`, and `TestDispatchingPlatforms` (`hacatalog_test.go:152`) pins it; `extract.py:432` documents it. **M:** at the pin infrared dispatches on `schema`: `2026.10.4:components/mqtt/infrared.py:76-80` (`DISCOVERY_SCHEMA_MAPPING[config_value[CONF_SCHEMA]]`), `:83-86` (`INFRARED_BASE_SCHEMA`, `Required(CONF_SCHEMA): Any("emitter", "receiver")`), `:90`, `:100`, `components/mqtt/const.py:56` (`CONF_SCHEMA = "schema"`); both variants in `data/mqtt.json` carry `schema` as a **required** key, contradicting their own discriminator. At `2026.11.3` the same key via `probatio.TaggedUnion(CONF_SCHEMA, …)` (`infrared.py:93`). Consumer effect read in go-hamqtt: `discovery/validate.go:368` and `discovery/inspect.go:669` select `schema.Variants[str(body, schema.Discriminator)]`; a correct infrared payload has no `device_class`, so the lookup misses and the union branch runs with `checkRequired = false` (`validate.go:369-382`) — required infrared keys (`schema`, `command_topic`, `state_topic`) are never checked; a payload that does carry `device_class: emitter` is told `device_class` is illegal and `schema` missing. **I:** no consumer publishes infrared today (grep), so the harm is latent; the data is still wrong at the pin. **Fix:** read the discriminator instead of naming it: a `probatio.TaggedUnion` DISCOVERY_SCHEMA yields its tag key (attribute name to confirm in probatio at the pinned version), else the single `Required` key of the base schema in `vol.All(base, fn)`; fail (`_fail`) when neither is found. Test: `TestDispatchingPlatforms` wants `{"infrared", "schema", …}` and asserts that the discriminator is a required key of every variant (the self-consistency the wrong value fails today). |
| CR-P1-data-51 | **medium** | open | **"No unit" is dropped from the unit tables, so `NumberDeviceClassUnits` misstates core.** `_sorted_strs` skips `None` (`script/extract.py:88-94`), and `extract_relations` (`:417-420`) and the converters (`:381-382`) go through it. **M:** core at the pin: `components/number/const.py:539` `AQI: {None}`, `:594` `PH: {None}`, `:599` `POWER_FACTOR: {UnitOfRatio.PERCENTAGE, None}`; `util/unit_conversion.py:951-956` `UnitlessRatioConverter.VALID_UNITS = {None, ppb, ppm, %}`. Data: `relations.json` `number_device_class_units.aqi = []`, `.ph = []`, `.power_factor = ["%"]`; `units.json` `converters.unitless = ["%", "ppb", "ppm"]`. The same fact in Stage 0's `sensor.json` keeps `null`, which `LoadSensor` decodes to `""` (probe: `sensor aqi [""] pf ["%" ""]`), so two tables spell "no unit" two ways (`""` vs absent). And `[]` for aqi now reads like "no unit admitted" while `monetary` (absent in core and data) reads "unconstrained". **I:** a consumer checking a number's unit against the table rejects a unitless `power_factor` that Home Assistant accepts (MQTT `number` validates against `DEVICE_CLASS_UNITS`, the same table), and cannot express aqi/ph at all. **Fix:** keep `None` as `""` in the unit tables (a dedicated `_unit_strs`, not `_sorted_strs`), document on `NumberDeviceClassUnits`, `Sensor.DeviceClassUnits` and `Units.Converters` that `""` means "no unit" and an absent key "unconstrained"; test `TestNoUnitIsAUnit` (number aqi/ph = `[""]`, power_factor ⊇ `{"%", ""}`, converters.unitless ∋ `""`). hadiff classifies the regeneration as additive. |
| CR-P1-gen-52 | **medium** | open | **Exclusion and inclusion groups are silently dropped; `Required` is the only constraint the schema tables carry.** `collect_schema` records `required = type(marker).__name__ == "Required"` (`script/extract.py:221`) and nothing else about the marker. **M:** at the pin `availability_topic` and `availability` are `Exclusive(…, "availability")` (`components/mqtt/schemas.py:81-83`, `:99`; in `MQTT_ENTITY_COMMON_SCHEMA` and so in every platform), `url_topic`/`image_topic` `Exclusive(…, "image_topic")` (`components/mqtt/image.py:67-68`), and three `Inclusive` pairs: fan `preset_mode_command_topic`+`preset_modes` (`fan.py:144-149`), climate `preset_mode_command_topic`+`preset_modes` (`climate.py:309-314`), humidifier `available_modes`+`mode_command_topic` (`humidifier.py:123-128`). In `data/mqtt.json` each is `required: false` with no trace of the group; `SchemaKey`'s doc (`hacatalog.go:68`) says "vol.Required rather than vol.Optional". **I:** these are declarative schema facts, not the `validate_*` control flow `CLAUDE.md` "What cannot be generated" excludes; a consumer that sends `preset_mode_command_topic` without `preset_modes` (or both availability forms) is refused by Home Assistant for the whole entity while the catalog called every key optional. **Fix:** add `exclusive` and `inclusive` (group name, `omitempty`) to the schema-key JSON and to `SchemaKey`, read from the marker's group attribute (`group_of_exclusion` / `group_of_inclusion` in voluptuous; confirm in probatio); test that the five groups above exist and that each group has ≥ 2 members on its platform. The same shape carries decision 14's `required_one_of` (below). |
| CR-P1-conc-53 | low | open | **A consumer can mutate the cached tables and the exported `Platforms` for every other user in the process.** `table.get` returns `t.value` (`hacatalog.go:202-214`), whose maps and slices are the cache; `Platforms` is an exported `var` slice (`gen_vocab.go`, written by `script/gen/main.go:146-155`). **M:** probe: `delete(m.Platforms, "sensor")` and `m.SupportedComponents[0] = "hacked"` after one `LoadMQTT` → a second `LoadMQTT` has no `sensor` and the first component `hacked`; `LoadEnums()["hvac_mode"][0] = "x"` persists; `hacatalog.Platforms[0] = "zzz"` persists. The contract is documented ("treat them as read-only", `hacatalog.go:19-20`, `README.md:27`). **I:** go-ha2fabric links go-hamqtt and go-hamapping, which both call `LoadMQTT` (`go-hamqtt/discovery/validate.go:495`, `render.go:560`; `go-hamapping/value.go:85`): one library's slip corrupts the other's view and, concurrently, is a data race. No consumer mutation was found by grep (not exhaustive). **Fix (decision 4 permits the break):** return deep copies from `Load*` (the tables are small; or copy-on-`get` with the decoded value kept private), and make `Platforms` a function `Platforms() []Platform` returning a fresh slice; test that a mutated result does not reach the next call. Alternatively keep the sharing and state it as a hard contract in the package doc with the race consequence — the cheaper option, but it leaves the class open. |
| CR-P1-gen-54 | low | open | **Incomplete fix of CR-P0-gen-20: several extractor reads still default silently.** `92e3ec5` made `_resolve`, the platforms and the converters fail loudly, but **M:** `collect_schema(getattr(schemas_mod, "<NAME>", None), …)` for the four bundle/common/device/origin schemas (`script/extract.py:518-532`) yields `{}` when the symbol is renamed; `getattr(sensor_const, "DEVICE_CLASS_STATE_CLASSES"/"UNITS_PRECISION"/"DEFAULT_PRECISION_LIMIT"/"AMBIGUOUS_UNITS", {}/None)` (`:393`, `:398`, `:403`, `:413`), `getattr(number_const, "DEVICE_CLASS_UNITS", {})` (`:419`), `ALARM_CONTROL_PANEL_SUPPORTED_FEATURES` (`:537-539`), `SERVICE_TO_STRING`/`DEFAULT_SERVICE_STRINGS` (`:542-546`) all fall back without `_fail`; Stage 0 skips an unparsable `icons.json` with `continue` (`:253-256`); `extract_units` accepts zero `UnitOf*` classes (`:364-369`). `entity_common_schema` has no test guard at all (`hacatalog_test.go` reads it nowhere). **I:** hadiff now classifies a vanished key as breaking and the tag waits for the owner (decision 11), so the drop is caught downstream, but only as a confusing "everything removed" diff, not at its cause. **Fix:** a `_require(module, name)` helper that `_fail`s on a missing symbol, used at every site above; Stage 0 `_fail`s on a JSON error; a test that each of the four schema tables and `units.enums` is non-empty. |
| CR-P1-gen-55 | low | open | **hadiff calls three consumer-breaking changes additive.** `walkRemoved` (`script/hadiff/main.go:256-312`) walks only the old tree's keys and treats scalars as free. **M (read):** (a) a **new key with `required: true`** on an existing schema — every payload valid yesterday is refused today, the mirror image of the `required` flip hadiff does call breaking (`:274-278`, `TestRequiredFlipIsBreaking`); (b) a new `allowed` list on an existing key, or a changed `type` (`"int"` → `"float"`); (c) a changed `discriminator` (the data-50 fix itself is such a change). **I:** low because decision 11 puts every tag behind the owner and v0 maps breaking to a minor only; the verdict still sets the bump and the release note. **Fix:** in `walkRemoved`'s object case, also visit keys of `b` absent in `a` and report a child object with `required: true` as `… added as required`; treat a change of `type`, `discriminator`, and an appearing `allowed`/`exclusive`/`inclusive`/`required_one_of` as breaking; tests per case. |
| CR-P1-data-56 | low | open | **`allowed` misses every list-of-`In` validator, and `ColorMode`'s doc overclaims.** `_allowed_values` (`script/extract.py:128-142`) looks at `.container` and `.validators` but not into a list validator `[In(…)]`. **M:** at the pin `light` json `supported_color_modes` is `All(EnsureList(), [In(VALID_COLOR_MODES)], …)` (`components/mqtt/light/schema_json.py:121-125`), `vacuum.supported_features` `[In(STRING_TO_SERVICE.keys())]` (`components/mqtt/vacuum.py:185`), `alarm_control_panel.supported_features` `[In(ALARM_CONTROL_PANEL_SUPPORTED_FEATURES)]` (`alarm_control_panel.py:75`); all three carry no `allowed` in `data/mqtt.json`. `vocab.go:263` (`ColorMode` doc) says "MQTT does constrain this one: supported_color_modes is schema-validated", but `ColorMode.Valid()` accepts `"unknown"`, which `VALID_COLOR_MODES` excludes (`components/light/const.py:59`, `:75-85`). **Fix:** descend into a one-element list validator in `_allowed_values` (and `_value_type` already says `list`); the ColorMode doc then points at `Variants["json"].Keys["supported_color_modes"].Allowed` as the MQTT whitelist and says that `Valid` covers the enum, including `unknown`. |
| CR-P1-api-57 | low | open | **`LoadIcons` silently drops `state_attributes`.** **M:** `data/icons.json` carries a `state_attributes` block for the `_` entry of climate, fan, humidifier, light and water_heater (5 entries, e.g. climate's per-`fan_mode`/`hvac_action` icons); `Icon` (`hacatalog.go:186-190`) has `Default`, `State`, `Range` only, so the decode discards it (`encoding/json` ignores unknown fields). **I:** the data is in the artefact and reachable only through `ReadFile`. **Fix:** add `StateAttributes map[string]Icon \`json:"state_attributes,omitempty"\`` (the nested shape is again default/state); a test that decodes `icons.json` with `DisallowUnknownFields` into the accessor types, for every table, so a new upstream field fails here instead of vanishing. |
| CR-P1-api-58 | note | open | `Allowed []string` stringifies numeric whitelists: `qos` `["0","1","2"]` (type `int`), climate/water_heater `precision` `["0.1","0.5","1"]` (type `float`), sorted as strings (`_sorted_strs`, `script/extract.py:88-94`). And `qos` carries `allowed` on one schema only, because `valid_qos_schema` (`components/mqtt/util.py:46` wraps it in a function) hides the `In` everywhere else. **Fix:** document that `Allowed` is the string form of the values (compare after formatting with `Type`), or emit typed JSON values; not worth a break on its own. |
| CR-P1-data-59 | note | open | Two bundle facts the API cannot express, both relevant to decision 14: `ENTITY_PLATFORMS` (`2026.10.4:components/mqtt/const.py:388-419`, all of `SUPPORTED_COMPONENTS` except `device_automation` and `tag`) — the platforms for which a bundle component needs `unique_id` (`schemas.py:199-204`) and, from 2026.11, the whitelist for a child device's components (`2026.11.3:schemas.py:282-287`); and the device block's "identifiers or connections" rule (`2026.10.4:schemas.py:123-130`, `:155`). go-hamqtt hand-ports both (`discovery/inspect.go:117-119`). **Fix:** extract `ENTITY_PLATFORMS` as `entity_platforms`; the either-or as `required_one_of` (design below). |
| CR-P1-doc-60 | low | open | **Incomplete fix of CR-P0-sup-01 (folded sup-29):** `README.md:15-16` still says the catalog is "regenerated automatically on every stable Home Assistant release"; the catalog has been at 2026.10.4 since 2026-11-05 and, after decision 11, no release happens without the owner. **Fix:** "checked daily against every stable Home Assistant release; a regeneration becomes a pull request and, when the catalog changed, a release after the owner approves it — `SnapshotVersion` says which release a tag carries". |
| CR-P1-doc-61 | low | open | **The µ claim contradicts core and the package's own doc.** `CLAUDE.md:72-74` ("Home Assistant discards a whole discovery config over the wrong one") and `hacatalog_test.go:245-247` ("a payload that disagrees is discarded with no error anywhere") vs `hacatalog.go:149-154` (accepted, advisory). **M:** core at the pin rewrites before checking, in MQTT itself: `2026.10.4:components/mqtt/sensor.py:141-142` (`config[CONF_UNIT_OF_MEASUREMENT] = AMBIGUOUS_UNITS.get(unit, unit)`) and then validates the rewritten unit (`:148-153`). **Fix:** correct both sentences to the advisory reading, citing `components/mqtt/sensor.py:141-142` at the pin. |
| CR-P1-cite-62 | note | open | `hacatalog.go:150-152` and `script/extract.py:405-409` cite "`sensor/__init__.py`'s `_native_unit_of_measurement_compat`". **M:** at the pin the property is `__native_unit_of_measurement_compat` (double underscore, name-mangled) at `2026.10.4:components/sensor/__init__.py:513-523`; at 2026.11.3 it moved to `components/sensor/entity.py:445`; and the MQTT path that matters is `components/mqtt/sensor.py:141-142` (doc-61). **Fix:** cite the MQTT line, with the tag. |
| CR-P1-doc-63 | low | open | **There is no `CHANGELOG.md`**, while decision 4 makes every API break carry "a `CHANGELOG.md` line and a migration note", and phase 1 proposes several (conc-53, decision 14's fields, data-50's value). **Fix:** create it with the phase-0 changes already merged (hadiff contract, gen failures) and an "Unreleased" section; `CLAUDE.md` "Versioning and release" names it. |
| CR-P1-doc-64 | note | open | Small doc slips, all **M** (read): `hacatalog_test.go:394-396` says `max` is "an integer on `cover`" — cover has no `max`; it is `text` (`data/mqtt.json`); `hacatalog_test.go:332` "guards the sed-stamping in regenerate.sh" — the stamp is `script/stamp.sh:38-39`; `script/gen/main.go:21` "Run it through `make regenerate`" — `script/stamp.sh:36` runs it; `hacatalog.go:129-131` "the two platforms" — `feature_strings` has three keys (`alarm_control_panel`, `vacuum`, `vacuum_default`), the third not a platform; `NOTICE.md:128-133` lists the original code without `script/hadiff/`, `script/internal/vocab/` and the tests other than `hacatalog_test.go` (coordinator's file). |
| CR-P1-doc-65 | note | open | `CLAUDE.md:166-197` (model table: Fable reads the reference, plans, reviews) and `.claude/agents/hunt.md:4` (`model: fable`) contradict decision 7 ("every role Opus (owner rule of 2026-11-24 in place of Fable)"). **Fix:** one sentence under "Which model does which work" that Fable's rows run on Opus until the owner lifts the rule, and `hunt.md` `model: opus`; or leave the file as the standing rule and say so. |
| CR-P1-gen-66 | note | open | Trap 2 is guarded by dead code, and its live form is unguarded. **M:** `extract_units` filters `not name.startswith("UnitOf")` (`script/extract.py:365`), so the `_DEPRECATED_` test before it can never fire (every `_DEPRECATED_*` at `2026.10.4:const.py:811-830` lacks the prefix). Deprecated enum *members* are extracted unmarked: `MediaPlayerState.STANDBY`, deprecated for 2026.8.0 (`2026.10.4:components/media_player/const.py:73`, `:83`), is `MediaPlayerStateStandby` and `Valid()`. **Fix:** keep the filter but say in `CLAUDE.md` that the prefix filter is what protects; consider recording `EnumWithDeprecatedMembers`'s `deprecated` map (as `enums_deprecated`) so a consumer can avoid emitting them. |
| CR-P1-gen-67 | note | open | The snapshot stamp has three validators that disagree. **M:** `script/gen/main.go:73-74` (and `hacatalog_test.go:367-368`) accept `b`/`rc`/`.dev` versions and refs up to 128 characters; `script/extract.py:561-562` and `script/stamp.sh:26`, `:30` accept only plain CalVer and refs up to 64. Fail-closed in every combination (the strict ones run first). **Fix:** one pattern pair, the strict one, in all four places (or gen reads the extractor's). |
| CR-P1-gen-68 | note | open | `SensorDeviceClassPm4` / `NumberDeviceClassPm4` (`gen_vocab.go:224`, `:444`) beside `PM1`, `PM10`, `PM25`: `pm4` is missing from `initialisms` (`script/internal/vocab/vocab.go:276-281`). **Fix:** add it in the break window of decision 4 (a renamed constant; hadiff reports it as removed + added, i.e. breaking), with a CHANGELOG line. |
| CR-P1-test-69 | low | open | **An added vocabulary is silently not generated.** `source` iterates `vocab.List` (`script/gen/main.go:158-169`) and ignores any other key of `enums.json`; nothing pairs `ENUM_TARGETS` (`script/extract.py:269-297`) with `vocab.List` (`script/internal/vocab/vocab.go:244-272`). **M:** both have 27 entries with the same keys today. **I:** a new `ENUM_TARGETS` line ships its values in `enums.json` with no Go type and no failure — the inverse of the missing-vocabulary case phase 0 fixed. **Fix:** gen fails on an `enums.json` key not in `vocab.List` (or a test asserting set equality of the two). |
| CR-P1-test-70 | note | open | `TestEveryPlatformHasASchema` flags a platform with fewer than four keys (`hacatalog_test.go:119`); `device_automation` has exactly four (`data/mqtt.json`), `tag` six. One upstream key removal there trips the meta-schema alarm for the wrong reason. **Fix:** apply the threshold to the platforms with ≥ 20 keys today, or exempt `device_automation` and `tag` by name with the reason. |

No finding of this unit is security-relevant; there is no held file for G.

Not findings (checked and clean): Stage 0 tables equal core at the pin; the
27 vocabularies and 16 feature flags equal core's classes (AST); the
abbreviation tables equal core; `SUPPORTED_COMPONENTS` is a tuple in core
(`2026.10.4:components/mqtt/const.py:423-456`), so `Platforms` has a stable
order; the converter `UNIT_CLASS` values are unique (`util/unit_conversion.py`,
31 classes = 31 keys); every list the extractor writes is either in core's
declaration order or sorted, and `write_json` sorts keys (`extract.py:606`):
the output is deterministic (phase 0 measured byte-identical re-extraction);
`gen_vocab.go` reproduces from `data/` byte for byte; `table.get` is race-free
for readers (`sync.Once`); the `DEVICE_DISCOVERY_SCHEMA` keys in the data (14)
equal core's at the pin (`schemas.py:79-120`, `:214-227`); the phase-0 cites in
`phase-0-verify.md` (`2026.10.4:schemas.py:217`; `2026.11.3:schemas.py:297-311`,
`:300`, `:303`, `:319-328`; `discovery.py:365`) hold.

## Decision 14 design

### Why the regeneration against 2026.11.3 fails

**M (logs, phase 0) and M (read, here):** the extraction succeeds; the
post-regeneration `go test` fails in `TestDeviceBundleSchema`
(`hacatalog_test.go:178-187`, then `:158`): "device bundle key "components" is
optional — want required". Core made `components` optional on purpose:
`2026.11.3:components/mqtt/schemas.py:300` `probatio.Optional(CONF_COMPONENTS)`
(was `Required` at `2026.10.4:schemas.py:217`), beside the new
`probatio.Optional(CONF_CHILD_DEVICES): [_CHILD_DEVICE_DISCOVERY_SCHEMA]`
(`:303`). The extractor reads core correctly; the test pins a fact that no
longer holds. No other test fails, and no vocabulary changes (AST diff above),
so this is the only blocker. With phase 0's hadiff the regeneration is now
**breaking** (`components.required flipped true -> false`), i.e. `v0.5.0`
behind the owner's approval.

### Core's rule at 2026.11.3

- **At least one of `components` or `child_devices`:**
  `validate_device_discovery_components`, `2026.11.3:components/mqtt/schemas.py:319-328`
  (`if CONF_COMPONENTS not in config and CONF_CHILD_DEVICES not in config: raise
  Invalid("At least one of 'components' or 'child_devices' is required")`),
  applied after the schema at `components/mqtt/discovery.py:365`
  (`validate_device_discovery_components(DEVICE_DISCOVERY_SCHEMA(device_payload))`).
- Same function, control flow (stays in go-hamqtt): component IDs unique across
  the device and its children (`:329-337`), child identifiers unique (`:338-341`)
  and disjoint from the device's (`:342-350`).
- **Child device bundle:** `_CHILD_DEVICE_DISCOVERY_SCHEMA` (`:289-295`) =
  `MQTT_ENTITY_CHILD_DEVICE_INFO_SCHEMA` (`:163-170`: `identifiers` Required,
  `Length(min=1)`; `name` Optional) + `components` Required, whose platform must
  be in `ENTITY_PLATFORMS` (`:282-287`; `const.py:395`), not
  `SUPPORTED_COMPONENTS`.
- **Two device-info schemas:** the bundle's `device` is now
  `MQTT_DEVICE_INFO_SCHEMA` (`:205-211`, `:299`, strict, no `child_device`);
  the per-entity `device` is `MQTT_ENTITY_DEVICE_INFO_SCHEMA` (`:193-201`), which
  gains `Optional(CONF_CHILD_DEVICE)` (`:197`). The extractor reads the latter
  into `device_info_schema` (`script/extract.py:526-528`), so a plain catch-up
  would advertise `child_device` as legal in a bundle's device block, which Home
  Assistant refuses.

### Proposed change (design only)

1. **`script/extract.py`**
   - Navigate from the public bundle schema by key instead of by module symbol
     (robust across both tags, and fails loudly via gen-54's `_require`):
     `bundle_device_info_schema` = the validator of key `device` in
     `DEVICE_DISCOVERY_SCHEMA.schema`; `child_device_discovery_schema` = the
     element schema of key `child_devices` (absent at 10.4 → `{}`); keep
     `device_info_schema` as the per-entity form and say so.
   - `entity_platforms` = `list(mqtt_const.ENTITY_PLATFORMS)` (values), in
     core's order.
   - `device_discovery_required_one_of`: a declared list of groups
     (`[["child_devices", "components"]]`, cited `schemas.py:319-328` @
     2026.11.3), **verified against core's own validator** before it is
     written, so the declaration cannot outlive the rule: if
     `schemas.validate_device_discovery_components` exists, call it on
     `{"device": {"identifiers": ["p"]}}` (must raise `probatio.Invalid`), on the
     same plus `"components": {}` and plus `"child_devices": []` (must pass); any
     other outcome → `_fail("device bundle rule", …)`. If the function does not
     exist (10.4), emit `[]` — the schema's own `Required` carries the fact. The
     same probe pattern serves `device_info_required_one_of =
     [["connections", "identifiers"]]` against
     `validate_device_has_at_least_one_identifier` (`2026.10.4:schemas.py:123-130`,
     `2026.11.3:schemas.py:133-140`).
   - With gen-52: `exclusive`/`inclusive` per key from the marker.
2. **`data/mqtt.json` (schema)** — new top-level keys, all additive:
   `bundle_device_info_schema`, `child_device_discovery_schema`,
   `entity_platforms`, `device_discovery_required_one_of`,
   `device_info_required_one_of` (lists of sorted string lists, sorted).
3. **`hacatalog.go`** — fields on `MQTT`:
   `BundleDeviceInfoSchema`, `ChildDeviceDiscoverySchema map[string]SchemaKey`;
   `EntityPlatforms []string`; `DeviceDiscoveryRequiredOneOf`,
   `DeviceInfoRequiredOneOf [][]string` with the doc "each inner list names keys
   of which Home Assistant requires at least one; `Required` on each member is
   false". `SupportedComponents` doc: "whitelist for a bundle's
   `components[*].platform`; a child device's components use `EntityPlatforms`".
   Additive in Go; one `CHANGELOG.md` line (doc-63).
4. **`TestDeviceBundleSchema`** — pin the rule, not the flag:
   - `device` and `origin` Required (unchanged);
   - a bundle without `components` must be invalid: `components` is Required,
     **or** some group in `DeviceDiscoveryRequiredOneOf` contains `components`
     and every member of that group is a key of `DeviceDiscoverySchema`;
   - every member of every group is a key of its schema and not Required
     (catches a stale declaration);
   - `EntityPlatforms ⊆ SupportedComponents`, non-empty;
   - if `DeviceInfoSchema` has `child_device`, `BundleDeviceInfoSchema` must not
     (the strict bundle block).
   The test passes on the 2026.10.4 data (components Required) and on the
   2026.11.3 data (the group), so it lands first and does not hold the catch-up
   hostage again.
5. **hadiff** — no new code needed for the groups (a removed group is a removed
   list member → breaking); with gen-55, an added group is breaking too.
6. **Order:** (a) the extractor, struct and test change, with `data/`
   regenerated at **2026.10.4** (only new keys appear; reproduce.yml must see the
   regenerated tables in the same pull request); (b) data-50 and data-51 in the
   same wave (both change data at the pin); (c) then the catch-up to 2026.11.3
   by dispatch, behind decision 11's gate; hadiff will say breaking
   (`components.required` flip), so `v0.5.0`, with the migration note
   "`components` may be absent when `child_devices` is present; read
   `DeviceDiscoveryRequiredOneOf`".

### Every other change 2026.10.4 → 2026.11.3 the catch-up carries

- **Typed vocabularies (`gen_vocab.go`): none.** All 27 enum classes and 16
  feature flags identical (AST, both tags); `SUPPORTED_COMPONENTS` unchanged
  (`2026.11.3:components/mqtt/const.py:430-463`). `TextMode` moved from
  `components/text/__init__.py:74` to `components/text/const.py:34`, still
  importable from `homeassistant.components.text` (I: re-export, read).
- **`features.json`, `units.json`, `relations.json`, `sensor.json`: no change.**
  `const.py` differs only in `MINOR_VERSION`/`PATCH_VERSION` (`:25-26`);
  `util/unit_conversion.py` identical; `components/sensor/const.py` adds only
  `UPTIME_*` and `TEMPERATURE_UNITS` (`:86-90`); `components/number/const.py`
  adds `NumberService` enums (`:713-724`); `generated/sensor.json` identical.
- **`device_classes.json`:** new domain `radio_frequency: ["receiver",
  "transmitter"]` (`generated/device_classes.json:129-132`).
- **`icons.json`:** `radio_frequency` gains `receiver: {default: "mdi:antenna"}`.
- **`mqtt.json`:**
  - `abbreviations` + `"cdevs": "child_devices"` (`abbreviations.py:21`);
    `device_abbreviations` + `"cdev": "child_device"` (`:294`);
  - `device_discovery_schema`: `components` required → optional (`schemas.py:300`),
    new `child_devices` (optional, type `list`, `:303`); `encoding` now
    `valid_encoding` (`:309`; type stays `str` through its return annotation,
    `components/mqtt/util.py:340`; I);
  - `device_info_schema` (per-entity form): new `child_device` (optional, no
    type, `schemas.py:197`);
  - `sensor` and `binary_sensor` `entity_category` validated by
    `entity_category_without_config` (`sensor.py:90`, `binary_sensor.py:63`,
    `util.py:353-365`): same key, the "not `config`" restriction is control flow
    and not representable — a go-hamqtt port;
  - `light` and `infrared` dispatch via `probatio.TaggedUnion`
    (`light/__init__.py:34-41`, `infrared.py:91-93`); the extractor still takes
    the variants path (light's sub-schemas and infrared's
    `DISCOVERY_SCHEMA_MAPPING` remain), keys unchanged; infrared `timings`
    `Length(min=1)` → `NonEmpty()` (nested, not represented);
  - `tag` and `device_trigger` now validate `device` with the strict
    `MQTT_DEVICE_INFO_SCHEMA` (`tag.py`, `device_trigger.py`): no data effect;
  - `cv.removed(CONF_DEPRECATED_VIA_HUB, raise_if_present=False)` replaces
    `cv.deprecated` (`schemas.py:195`, `:207`): not represented.
- **New rules the catalog does not carry (go-hamqtt's, already ported there
  at 2026.11.1 per `go-hamqtt/discovery/inspect.go:120-130`):**
  `validate_child_device_has_unique_id` (`schemas.py:249-258`), the duplicate
  checks (`:329-350`), `remove_self_referencing_via_device` (`:143-160`).

## What I could not check

- Running `script/extract.py` against either tag: no venv, and building one
  needs the network; the 2026.11.3 deltas above are read, not extracted. The
  CI logs of phase 0 (hadiff `added: null`, `data_changed: true`) agree.
- probatio's attribute names for `TaggedUnion`'s tag key and for the
  `Exclusive`/`Inclusive` group (probatio is a PyPI package, not in the core
  export).
- `2026.11.0` (no export); consumers' code beyond grep for mutation of the
  shared tables.

## Files read (coverage)

| File | Lines | How |
| --- | --- | --- |
| `hacatalog.go` | 262 | whole |
| `hacatalog_test.go` | 442 | whole |
| `gen_vocab.go` | 1 202 | reproduced byte for byte from `data/`; structure and the cited constants read; 28 types, 296 constants |
| `script/extract.py` | 652 | whole |
| `script/gen/main.go` | 209 | whole |
| `script/gen/main_test.go` | 150 | whole |
| `script/gen/fuzz_test.go` | 204 | whole |
| `script/gen/testdata/fuzz/FuzzAdditiveKeepsConstants/47ee99290b424e3a` | 3 | whole |
| `script/gen/testdata/fuzz/FuzzAdditiveKeepsConstants/realistic-heat-cool` | 3 | whole |
| `script/hadiff/main.go` | 380 | whole |
| `script/hadiff/main_test.go` | 335 | whole |
| `script/internal/vocab/vocab.go` | 148 | whole |
| `script/internal/vocab/vocab_test.go` | 51 | whole |
| `script/stamp.sh` | 45 | whole (for the doc claims only; unit S owns it) |
| `data/device_classes.json` | 204 | equal to core at the pin (program) |
| `data/sensor.json` | 794 | equal to core at the pin (program) |
| `data/icons.json` | 1 146 | equal to core at the pin (program); key inventory |
| `data/enums.json` | 320 | every vocabulary listed; AST-compared with core's classes |
| `data/features.json` | 130 | every flag listed; vacuum, light, camera read against core |
| `data/units.json` | 497 | enum class set (29) and converter set (31) against core; unitless read |
| `data/relations.json` | 739 | ambiguous units, precision limit, energy, number units against core |
| `data/mqtt.json` | 6 958 | abbreviations equal; device bundle keys; every `required` and `allowed`; types per key; infrared, image, fan, climate, humidifier, light, vacuum, alarm samples against core |
| `data/snapshot.json` | 5 | whole |
| `README.md` | 117 | whole |
| `CLAUDE.md` | 349 | whole |
| `NOTICE.md` | 53 | whole |
| `CHANGELOG.md` | — | does not exist (doc-63) |
| `.claude/agents/guard.md` | 75 | whole |
| `.claude/agents/hunt.md` | 60 | whole |
| `.claude/agents/impl.md` | 66 | whole |
| `.claude/agents/sweep.md` | 47 | whole |
| `notes/review/2026-11-28/`: `README.md`, `decisions.md`, `phase-0-evidence.md`, `phase-0-register.md`, `phase-0-verify.md`, `phase-0-fix-go.md`; `threat-model.md` (findings and §5.6); `held/*` | — | as briefed |
