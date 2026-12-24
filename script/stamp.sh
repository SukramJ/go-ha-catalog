#!/usr/bin/env bash
# SPDX-License-Identifier: MIT
# Copyright (C) 2026 The go-ha-catalog Authors.
#
# Turn an extracted data/ into the committed Go side: regenerate the typed
# vocabularies and stamp SnapshotVersion / SnapshotRef in hacatalog.go.
#
# Usage: script/stamp.sh
#
# This is the half of a regeneration that never runs Home Assistant's code, so
# the publishing job of regenerate-on-ha-release.yml runs it from main's tree
# over the data/ the unprivileged extract job uploaded. Everything read from
# data/snapshot.json is validated before it reaches Go source.
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
# The pin has one home, the Makefile's GOFUMPT_VERSION; read it from there.
GOFUMPT_VERSION="$(sed -n 's/^GOFUMPT_VERSION[[:space:]]*?\{0,1\}=[[:space:]]*\(v[0-9][0-9.]*\)$/\1/p' "$ROOT/Makefile")"
[ -n "$GOFUMPT_VERSION" ] || { echo "Makefile: GOFUMPT_VERSION not found" >&2; exit 1; }
GOFUMPT="${GOFUMPT:-go run mvdan.cc/gofumpt@$GOFUMPT_VERSION}"

SNAP="$ROOT/data/snapshot.json"
VERSION="$(jq -er '.version' "$SNAP")"
REF="$(jq -r '.ref // empty' "$SNAP")"
[ -n "$REF" ] || REF="$VERSION"

# The same patterns script/extract.py writes them with; a value outside them
# never reaches the sed below.
[[ "$VERSION" =~ ^[0-9]{4}\.[0-9]{1,2}\.[0-9]+$ ]] || {
	echo "data/snapshot.json: version '$VERSION' is not Home Assistant CalVer" >&2
	exit 1
}
[[ "$REF" =~ ^[0-9A-Za-z][0-9A-Za-z._-]{0,63}$ ]] || {
	echo "data/snapshot.json: ref '$REF' is not a plain tag description" >&2
	exit 1
}

echo "generating typed vocabularies"
(cd "$ROOT" && go run ./script/gen -data data -out gen_vocab.go)

sed -i.bak "s/^const SnapshotVersion = \".*\"$/const SnapshotVersion = \"$VERSION\"/" "$ROOT/hacatalog.go"
sed -i.bak "s/^const SnapshotRef = \".*\"$/const SnapshotRef = \"$REF\"/" "$ROOT/hacatalog.go"
rm -f "$ROOT/hacatalog.go.bak"

# gofumpt, as `make generate` and ci.yml's codegen check use it.
(cd "$ROOT" && $GOFUMPT -w hacatalog.go gen_vocab.go)

echo "stamped Home Assistant $VERSION ($REF)"
