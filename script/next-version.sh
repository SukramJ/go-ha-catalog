#!/usr/bin/env bash
# SPDX-License-Identifier: MIT
# Copyright (C) 2026 The go-ha-catalog Authors.
#
# Print the next module tag for a catalog regeneration.
#
# Usage: script/next-version.sh <bump>      bump ∈ {major, minor, none}
#        script/next-version.sh --latest  the last plain release tag
#
# `bump` is hadiff's verdict, not a hand-picked level: "major" means a breaking
# catalog change — a generated constant removed or changed in value, a data
# fact removed, or a constraint tightened (CLAUDE.md, "Versioning and release").
#
# The module stays in v0.x deliberately. Go cannot express a SemVer major
# without changing the import path (v2 requires a `/v2` module-path suffix), so
# an automatic major bump would rewrite every consumer's imports over a single
# removed device class. In v0.x, SemVer already promises no compatibility, and
# consumers pin exact versions (openccu-loom ADR 0050) — so the mapping is:
#
#   hadiff "major" (breaking)    -> minor bump   v0.2.3 -> v0.3.0
#   hadiff "minor" (additive)    -> patch bump   v0.2.3 -> v0.2.4
#
# The removal is not hidden by this: the release title says so, and hadiff's
# report is the release body.
set -euo pipefail

BUMP="${1:?usage: script/next-version.sh <major|minor|none|--latest>}"

# Only plain release tags count: a pre-release or stray tag (v0.5.0-rc1,
# v0.9.0-test) would otherwise sort first and either break the arithmetic or
# make the next release skip versions.
LATEST="$(git tag --list 'v0.*' --sort=-v:refname | grep -E '^v0\.[0-9]+\.[0-9]+$' | head -1 || true)"
# --latest prints the last plain release tag (empty when there is none), for
# people. tag-on-regen-merge.yml inlines the same filter twice (classify and
# tag) so that nothing of the released tree runs: keep the three in step.
if [ "$BUMP" = "--latest" ]; then
	echo "$LATEST"
	exit 0
fi
if [ -z "$LATEST" ]; then
	# First release of a brand-new catalog.
	echo "v0.1.0"
	exit 0
fi

VERSION="${LATEST#v}"
IFS='.' read -r MAJOR MINOR PATCH <<<"$VERSION"

case "$BUMP" in
major) echo "v0.$((MINOR + 1)).0" ;;
minor) echo "v0.${MINOR}.$((PATCH + 1))" ;;
none)
	echo "nothing to release" >&2
	exit 1
	;;
*)
	echo "unknown bump: $BUMP" >&2
	exit 1
	;;
esac
