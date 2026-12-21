#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
modules=$(tools/modules.sh)
fail=0
while read -r _ dir; do
  if ! GOWORK=off go -C "$dir" build -mod=readonly ./...; then
    echo "build-pins: $dir failed (GOWORK=off go build -mod=readonly ./...)" >&2
    fail=1
  fi
done <<<"$modules"
exit "$fail"
