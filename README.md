# go-ha-catalog

The Home Assistant MQTT-discovery vocabulary as a versioned Go artifact:
device classes, state classes, units, entity features, icons, the
abbreviation tables, and — the point of the exercise — the **per-platform
discovery schema**, which is the authoritative list of which JSON keys Home
Assistant accepts on which platform.

It is a **data artifact, not a lookup framework**. It hands out facts as typed
constants and decoded tables; it does not decide which device class suits a
parameter, does not validate a payload and does not build a topic. That
semantics belongs in the consumer — see
[go-hamqtt](https://github.com/SukramJ/go-hamqtt).

Zero dependencies. The catalog is generated from a `home-assistant/core`
checkout and checked daily against the latest stable Home Assistant release; a
regeneration becomes a pull request and, when the catalog changed, a release
after the owner approves it — `SnapshotVersion` says which Home Assistant
release a tag carries.

## Usage

```go
import hacatalog "sukramj.dev/go-ha-catalog"

// Typed vocabularies — the compiler catches the typo.
dc := hacatalog.SensorDeviceClassEnergy
sc := hacatalog.StateClassTotalIncreasing

// Tables — decoded lazily and cached; each call returns your own copy.
mqtt, err := hacatalog.LoadMQTT()
keys := mqtt.Platforms["sensor"].Keys        // every legal key on `sensor`
_, legal := keys["state_class"]

rel, err := hacatalog.LoadRelations()
rel.SensorDeviceClassStateClasses["energy"]  // ["total", "total_increasing"]
rel.AmbiguousUnits                           // unit spellings HA rewrites, e.g. µ → μ
```

`light` and `infrared` do not validate directly — they dispatch to sub-schemas
on a discriminator key:

```go
light := mqtt.Platforms["light"]
light.Discriminator          // "schema"
light.Variants["basic"].Keys // the 74 keys of the basic schema
```

## What is generated, and what is not

**Generated as typed Go constants** (`gen_vocab.go`): the closed vocabularies a
consumer spells out in code — `Platform`, `SensorDeviceClass`, `StateClass`,
`EntityCategory`, `HVACMode`, `ColorMode` and 22 more.

**Kept as data**: the relational tables (device class → units, discovery
schemas, icons). They are looked up rather than written, and identifiers would
buy nothing.

**Deliberately not generated**: units. Their values are symbols like `°C`,
`µg/m³` and `W/m²`, which make poor Go identifiers — and one unit may have two
spellings, of which `AmbiguousUnits` names the one Home Assistant stores.

## Versioning

Two decoupled schemes, as in
[go-openccu-data](https://github.com/SukramJ/go-openccu-data):

- Module tags are **SemVer**, held in v0. A breaking catalog change — a
  removed or re-valued constant (a compile error or a silent meaning change
  for consumers), a removed data fact such as a schema key, a unit or a
  `required` flip, or a tightened constraint (a key added as required to an
  object that had keys, an `allowed` list appearing, a changed `type` or
  `discriminator`, an `exclusive`/`inclusive` group appearing or changing, a
  `*required_one_of` list appearing or changing unless it is or becomes
  empty, the first entry of an existing class in a
  table of allowed units or state classes), or a changed feature bit,
  abbreviation or unit rewrite — bumps the minor (`v0.4.0` → `v0.5.0`); an additive change — new
  constants, new keys, changed defaults, a constraint that vanished — bumps
  the patch. So exclude go-ha-catalog from an auto-merge of Dependabot's
  patch and minor updates rather than rely on a major bump.
- The tables describe exactly the release in `SnapshotVersion`. An older Home
  Assistant may not know a device class or unit in them, and may still know one
  that is gone; what to do with either is the consumer's decision.
- `SnapshotVersion` is Home Assistant's **CalVer** (`2026.9.1`) — an upstream
  CalVer can never be a Go major version. `SnapshotRef` records the exact
  checkout, so a catalog cut from a commit past a release tag is
  distinguishable from one cut from the release itself.

## Regeneration

Automatic: a scheduled workflow polls the `home-assistant/core` releases API
daily and regenerates on a new stable tag, pinned to its commit. Home
Assistant's code runs in a job without any secret; a separate job turns the
extracted tables into the Go side and opens a pull request that may touch
only the generated files. A release follows **only when the catalog actually
changed** — a patch release may leave the vocabulary as it is, as 2026.12.1 to
2026.12.3 did — and only after the owner approves it. A failing regeneration
opens an issue. A weekly job checks that the committed tables reproduce from
the release they name.

Manually, with Home Assistant's code confined to a container (podman or
docker):

```sh
make regenerate-container         # the snapshot's release; TAG=2026.11.3 for another
make generate                     # only re-run the Go codegen, no venv needed
make snapshot-version
```

`make regenerate-container` clones the release into a scratch directory,
installs its `requirements.txt` into a container volume keyed by the core
commit, extracts with the network off and with nothing of yours mounted but
the extractor and an empty output directory, then takes the tables through the
same checks as the workflow and stamps and tests on the host. The first run is
slow. `make regenerate HA_CORE=…` extracts from that checkout on the host, with
your rights and the network on, and refuses unless `ALLOW_HOST_REGEN=1`
(throwaway environments only).

## Development

```sh
make setup        # the pinned gofumpt and golangci-lint, as CI uses them
make check        # vet + gofumpt + golangci-lint + race tests
make fuzz-smoke   # every Fuzz target for 10 s
```

`make setup` installs into `$(go env GOPATH)/bin` (`~/go/bin` by default);
put that directory on `PATH`, or `make check` fails with
`gofumpt: command not found`.

## Security

Report a vulnerability privately, see [SECURITY.md](./SECURITY.md).

## Licensing

Code is MIT. The extracted vocabulary under `data/` (and its transcription in
`gen_vocab.go`) is derived from Home Assistant Core and carries the Apache
License 2.0 — see [`NOTICE.md`](./NOTICE.md).
