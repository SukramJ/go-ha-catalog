#!/usr/bin/env bash
# SPDX-License-Identifier: MIT
# Copyright (C) 2026 The go-ha-catalog Authors.
#
# Regenerate data/ locally with Home Assistant's code and its PyPI packages
# confined to a container, as the workflow confines them to a job without
# secrets. The trusted half (take-data.sh, stamp.sh, tests) runs on the host.
#
# Usage: script/regenerate-container.sh [<tag>]     default: SnapshotVersion
#        EXTRACT_TO=<dir> [EXTRACT_PY=<extract.py>] script/regenerate-container.sh [<tag>]
#
# The container sees core (read-only), a venv volume keyed by core's commit, the
# extractor alone (read-only) and an empty output directory — no home
# directory, no SSH agent, no repository, no container socket. The install run
# has network access; the extraction run has none.
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
ENGINE="${CONTAINER_ENGINE:-$(command -v podman || command -v docker || true)}"
[ -n "$ENGINE" ] || { echo "neither podman nor docker found" >&2; exit 1; }

TAG="${1:-$(sed -n 's/^const SnapshotVersion = "\(.*\)"$/\1/p' "$ROOT/hacatalog.go")}"
[[ "$TAG" =~ ^[0-9]{4}\.[0-9]{1,2}\.[0-9]+$ ]] || { echo "'$TAG' is not a Home Assistant release tag" >&2; exit 1; }

# Under the repository by default, not /tmp: a snap-packaged docker has a
# private /tmp and cannot mount the host's. The directory is gitignored.
mkdir -p "${REGEN_WORKDIR:-$ROOT/regen-work}"
WORK="$(mktemp -d "${REGEN_WORKDIR:-$ROOT/regen-work}/run.XXXXXX")"
trap 'rm -rf "$WORK"' EXIT
CORE="$WORK/core" OUT="$WORK/out"
mkdir -p "$OUT"

# A fresh, self-contained clone of exactly the tag — never ../core, never a
# worktree whose .git points back into a repository of the host.
echo "fetching home-assistant/core $TAG"
git init -q "$CORE"
git -C "$CORE" fetch -q --depth 1 https://github.com/home-assistant/core "refs/tags/$TAG:refs/tags/$TAG"
git -C "$CORE" -c advice.detachedHead=false checkout -q "refs/tags/$TAG"
SHA="$(git -C "$CORE" rev-parse HEAD)"
PYVER="$(tr -d '[:space:]' <"$CORE/.python-version")"
[[ "$PYVER" =~ ^[0-9]+\.[0-9]+(\.[0-9]+)?$ ]] || { echo "core's .python-version '$PYVER' is not a version" >&2; exit 1; }
PAHO="$(sed -n 's/.*"paho-mqtt==\([0-9.]*\)".*/\1/p' "$CORE/homeassistant/components/mqtt/manifest.json" | head -1)"
[ -n "$PAHO" ] || { echo "no paho-mqtt pin in core's mqtt manifest" >&2; exit 1; }
IMG_PY="$(sed -n 's/^FROM python:\([0-9.]*\)-slim@.*/\1/p' "$ROOT/script/Dockerfile.regen")"
case "$PYVER" in "$IMG_PY" | "$IMG_PY".*) ;; *)
	echo "core wants Python $PYVER, script/Dockerfile.regen ships $IMG_PY — update the image" >&2
	exit 1
	;;
esac

IMAGE="go-ha-catalog-regen:local"
"$ENGINE" build -q -t "$IMAGE" -f "$ROOT/script/Dockerfile.regen" "$ROOT/script" >/dev/null
VOLUME="ha-catalog-venv-${SHA:0:12}"
# Who owns the bind mounts inside the container depends on the engine:
# rootless podman maps the caller to root, keep-id maps them to their own
# uid; rootless docker maps container root to the caller, so root inside is
# the caller outside (and still unprivileged on the host); rootful docker
# takes the caller's uid directly.
case "$(basename "$ENGINE")" in
podman) USERFLAGS=(--userns=keep-id) ;;
*)
	if "$ENGINE" info --format '{{.SecurityOptions}}' 2>/dev/null | grep -q rootless; then
		USERFLAGS=(--user 0:0)
		ROOTLESS_DOCKER=1
	else
		USERFLAGS=(--user "$(id -u):$(id -g)")
	fi
	;;
esac
HARDEN=(--rm "${USERFLAGS[@]}" --read-only --tmpfs /tmp -e HOME=/tmp --cap-drop=ALL)
# no-new-privileges breaks every exec under some engines (the snap-packaged
# docker's AppArmor profile); keep it wherever it works and say so where not.
if "$ENGINE" run --rm --security-opt no-new-privileges "$IMAGE" true 2>/dev/null; then
	HARDEN+=(--security-opt no-new-privileges)
else
	echo "warning: $ENGINE cannot run with no-new-privileges here; running without it" >&2
fi
# A fresh volume is root-owned; hand it to the calling user once.
"$ENGINE" volume inspect "$VOLUME" >/dev/null 2>&1 || {
	"$ENGINE" volume create "$VOLUME" >/dev/null
	# Under rootless docker container root already is the caller, who owns
	# the fresh volume; a chown to the caller's uid would hand it to a sub-UID.
	if [ -z "${ROOTLESS_DOCKER:-}" ]; then
		ROOTFLAGS=()
		[ "$(basename "$ENGINE")" = podman ] && ROOTFLAGS=(--userns=keep-id --user 0)
		"$ENGINE" run --rm "${ROOTFLAGS[@]}" -v "$VOLUME:/venv" "$IMAGE" chown "$(id -u):$(id -g)" /venv
	fi
}

echo "installing Home Assistant $TAG's requirements into volume $VOLUME (slow the first time)"
"$ENGINE" run "${HARDEN[@]}" -v "$CORE:/core:ro" -v "$VOLUME:/venv" "$IMAGE" sh -ec "
	[ -x /venv/bin/python ] || python -m venv /venv
	/venv/bin/pip install --quiet --disable-pip-version-check -r /core/requirements.txt 'paho-mqtt==$PAHO'
	/venv/bin/pip freeze --disable-pip-version-check | sha256sum | sed 's/^/pip freeze: /'"

echo "extracting (no network)"
"$ENGINE" run "${HARDEN[@]}" --network=none -e PYTHONPATH=/core \
	-v "$CORE:/core:ro" -v "$VOLUME:/venv:ro" \
	-v "${EXTRACT_PY:-$ROOT/script/extract.py}:/x/extract.py:ro" -v "$OUT:/out" \
	"$IMAGE" /venv/bin/python /x/extract.py --core /core --out /out

# EXTRACT_TO=<dir> keeps the raw extraction there and touches nothing in the
# repository (for comparing an extractor change before taking it).
if [ -n "${EXTRACT_TO:-}" ]; then
	BAD="$(find "$OUT" -mindepth 1 \( ! -type f -o -path "$OUT/*/*" \) -print)"
	[ -z "$BAD" ] || { echo "the extraction wrote unexpected entries: $BAD" >&2; exit 1; }
	mkdir -p "$EXTRACT_TO"
	cp -P "$OUT"/* "$EXTRACT_TO"/
	echo "extraction of $TAG ($SHA) left in $EXTRACT_TO"
	exit 0
fi
"$ROOT/script/take-data.sh" "$OUT" "$TAG" "$SHA"
"$ROOT/script/stamp.sh"
echo "catalog regenerated from Home Assistant $TAG ($SHA) in a container; run make test"
