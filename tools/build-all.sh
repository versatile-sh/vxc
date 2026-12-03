#!/bin/sh
set -eu
cd "${1:-$(git rev-parse --show-toplevel)}"
lib=$(cd "$(dirname "$0")" && pwd)
for dir in $("$lib/modules.sh" | cut -d' ' -f2); do
  (cd "$dir" && { [ ! -f go.work ] || export GOWORK=$PWD/go.work; } && go build ./...) || { echo "build-all: go build ./... failed in $dir" >&2; exit 1; }
done
