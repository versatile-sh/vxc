#!/bin/sh
set -eu
cd "${1:-$(git rev-parse --show-toplevel)}"
for dir in $(go list -m -f '{{.Dir}}'); do
  (cd "$dir" && go build ./...) || { echo "build-all: go build ./... failed in $dir" >&2; exit 1; }
done
