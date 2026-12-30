#!/usr/bin/env bash
# Linux updater: builds cmd/bbupdate with Docker, so Go is not needed, and runs it.
# Usage: ./scripts/update_server.sh [bb-update flags] [install dir]
set -euo pipefail

TARGET_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
ARGS=()
while [ "$#" -gt 0 ]; do
  case "$1" in
    --update-assets) ARGS+=("-UpdateAssets") ;;
    -dir|--dir) TARGET_DIR="$2"; shift ;;
    -baseline-migrations|--baseline-migrations|-gdrive|--gdrive|-mediafire|--mediafire|-github-release|--github-release|-pat|--pat|-h5-source|--h5-source)
      ARGS+=("$1" "$2"); shift ;;
    -*) ARGS+=("$1") ;;
    *) TARGET_DIR="$1" ;;
  esac
  shift
done
TARGET_DIR="$(cd "$TARGET_DIR" && pwd)"

echo "Building bb-update..."
mkdir -p "$TARGET_DIR/bin"
docker run --rm -u "$(id -u):$(id -g)" -v "$TARGET_DIR:/src" -w /src \
  -e HOME=/tmp -e GOCACHE=/tmp/gocache -e GOMODCACHE=/tmp/gomod -e GOFLAGS=-buildvcs=false -e CGO_ENABLED=0 \
  golang:1.26-alpine go build -o bin/bb-update-linux ./cmd/bbupdate

exec "$TARGET_DIR/bin/bb-update-linux" -dir "$TARGET_DIR" "${ARGS[@]+"${ARGS[@]}"}"
