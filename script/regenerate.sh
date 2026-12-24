#!/usr/bin/env bash
# SPDX-License-Identifier: MIT
# Copyright (C) 2026 The go-ha-catalog Authors.
#
# Regenerate the embedded catalog from a home-assistant/core checkout.
#
# Usage: script/regenerate.sh <path-to-core-checkout>
#
# Builds (or reuses) a venv holding Home Assistant's own runtime
# requirements and runs the two extraction stages; script/stamp.sh then
# regenerates the typed Go vocabularies and stamps SnapshotVersion /
# SnapshotRef in hacatalog.go (skipped with EXTRACT_ONLY=1).
#
# This runs Home Assistant's code and every package its requirements.txt
# pulls from PyPI, with the rights of the calling user. CI runs it in a job
# that holds no secret; run it locally only in a throwaway environment (a
# container or VM without your credentials).
#
# Home Assistant is imported from the checkout rather than installed from PyPI:
# the checkout is what `git describe` can identify, and SnapshotRef
# exists so a catalog cut from another commit is distinguishable from one cut
# from the release tag.
set -euo pipefail

CORE="${1:?usage: script/regenerate.sh <path-to-home-assistant/core checkout>}"
CORE="$(cd "$CORE" && pwd)"
[ -f "$CORE/homeassistant/const.py" ] || {
	echo "not a home-assistant/core checkout: $CORE" >&2
	exit 1
}

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
# One venv per core commit (or version, for an export without .git): a venv
# reused across releases keeps packages core dropped, and the probatio trap of
# extract.py depends on what is importable.
KEY="$(git -C "$CORE" rev-parse --show-toplevel 2>/dev/null || true)"
if [ "$KEY" = "$CORE" ]; then
	KEY="$(git -C "$CORE" rev-parse --short=12 HEAD)"
else
	KEY="$(sed -n 's/^MAJOR_VERSION: Final = \([0-9]*\)$/\1/p; s/^MINOR_VERSION: Final = \([0-9]*\)$/.\1/p; s/^PATCH_VERSION: Final = "\(.*\)"$/.\1/p' "$CORE/homeassistant/const.py" | tr -d '\n')"
fi
[ -n "$KEY" ] || { echo "cannot identify the core tree at $CORE" >&2; exit 1; }
VENV="${HA_CATALOG_VENV:-$ROOT/.venv/$KEY}"
PYTHON="${PYTHON:-python3}"

# paho-mqtt is not in core's requirements.txt — it is the mqtt integration's own
# manifest dependency, and importing the platform modules needs it. No fallback
# version: a manifest the pattern no longer matches is a change to look at.
PAHO_VERSION="$(sed -n 's/.*"paho-mqtt==\([0-9.]*\)".*/\1/p' \
	"$CORE/homeassistant/components/mqtt/manifest.json" | head -1)"
[ -n "$PAHO_VERSION" ] || {
	echo "no paho-mqtt pin in core's mqtt manifest" >&2
	exit 1
}

if [ ! -x "$VENV/bin/python" ]; then
	echo "creating venv at $VENV"
	mkdir -p "$(dirname "$VENV")"
	"$PYTHON" -m venv "$VENV"
fi

echo "installing Home Assistant runtime requirements (this is slow the first time)"
"$VENV/bin/pip" install --quiet --upgrade pip
"$VENV/bin/pip" install --quiet -r "$CORE/requirements.txt"
"$VENV/bin/pip" install --quiet "paho-mqtt==$PAHO_VERSION"
echo "pip freeze: $("$VENV/bin/pip" freeze --disable-pip-version-check | sha256sum | cut -d' ' -f1)"

echo "extracting"
PYTHONPATH="$CORE" "$VENV/bin/python" "$ROOT/script/extract.py" \
	--core "$CORE" --out "$ROOT/data"

# A caller that only wants data/ (the unprivileged extract job) stops here.
[ "${EXTRACT_ONLY:-}" = 1 ] && exit 0

"$ROOT/script/stamp.sh"
echo "catalog regenerated from $CORE"
