#!/usr/bin/env bash
# SPDX-License-Identifier: MIT
# Copyright (C) 2026 The go-ha-catalog Authors.
#
# Take an untrusted extraction into data/: exactly the tables named in
# script/tables.txt, as flat regular files, with a snapshot.json that names
# the pinned Home Assistant release and commit.
#
# Usage: script/take-data.sh <dir> <tag> <commit>
#
# The regeneration workflow's build job and `make regenerate-container` both
# use it, so the checks between the untrusted extraction and the trusted
# stamping cannot drift apart.
set -euo pipefail

IN="${1:?usage: script/take-data.sh <dir> <tag> <commit>}"
TAG="${2:?usage: script/take-data.sh <dir> <tag> <commit>}"
COMMIT="${3:?usage: script/take-data.sh <dir> <tag> <commit>}"
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
TABLES="$ROOT/script/tables.txt"

fail() {
	echo "take-data: $*" >&2
	exit 1
}

BAD="$(find "$IN" -mindepth 1 \( ! -type f -o -path "$IN/*/*" \) -print)"
[ -z "$BAD" ] || fail "unexpected entries: $BAD"
diff <(cd "$IN" && ls -1 | LC_ALL=C sort) <(LC_ALL=C sort "$TABLES") >&2 ||
	fail "the extraction does not hold exactly the tables of script/tables.txt"

SNAP="$IN/snapshot.json"
[ "$(jq -c 'keys' "$SNAP")" = '["commit","ref","version"]' ] || fail "snapshot.json keys are not commit, ref, version"
[ "$(jq -r .version "$SNAP")" = "$TAG" ] || fail "snapshot.json version is not $TAG"
[ "$(jq -r .ref "$SNAP")" = "$TAG" ] || fail "snapshot.json ref is not $TAG"
[ "$(jq -r .commit "$SNAP")" = "$COMMIT" ] || fail "snapshot.json commit is not $COMMIT"

rm -f "$ROOT"/data/*.json
while read -r f; do cp "$IN/$f" "$ROOT/data/$f"; done <"$TABLES"
echo "took $(wc -l <"$TABLES") tables of Home Assistant $TAG ($COMMIT)"
