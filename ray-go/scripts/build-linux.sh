#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."

architecture="${1:-amd64}"
case "$architecture" in amd64|arm64) ;; *) echo 'architecture must be amd64 or arm64' >&2; exit 1 ;; esac
output="${2:-build}"
go_command="${GO:-go}"
if [[ "$(GOTOOLCHAIN=local "$go_command" env GOVERSION)" != 'go1.27.5' ]]; then
  echo 'use the pinned go1.27.5 toolchain' >&2
  exit 1
fi
version="${BUILD_VERSION:-dev}"
commit="${BUILD_COMMIT:-$(git rev-parse --verify HEAD)}"
if [[ -z "${BUILD_COMMIT:-}" && -n "$(git status --porcelain -- .)" ]]; then commit="${commit}-dirty"; fi
if [[ ! "$version" =~ ^[A-Za-z0-9._-]+$ || ! "$commit" =~ ^[A-Za-z0-9._-]+$ ]]; then
  echo 'invalid build identity' >&2
  exit 1
fi
mkdir -p "$output"
target="ray-go-linux-$architecture"
GOTOOLCHAIN=local CGO_ENABLED=0 GOOS=linux GOARCH="$architecture" GOAMD64=v1 GOARM64=v8.0 \
  "$go_command" build -mod=readonly -trimpath -buildvcs=false \
  -ldflags="-s -w -buildid= -X main.buildVersion=$version -X main.buildCommit=$commit" \
  -o "$output/$target" .
(cd "$output" && shasum -a 256 "$target" > "$target.sha256")
