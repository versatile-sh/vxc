#!/usr/bin/env bash
set -uo pipefail
cd "$(git rev-parse --show-toplevel)"
fail=0
download() { echo "ci-modcache: $*" >&2; "$@" || { echo "ci-modcache: failed: $*" >&2; fail=1; }; }

scratch=$(mktemp -d)
trap 'rm -rf "$scratch"' EXIT
download go mod download
git ls-files '*go.sum' '*go.work.sum' | grep -v /testdata/ | xargs cat | awk 'NF >= 3 { sub("/go.mod$", "", $2); print $1 "@" $2 }' | grep -v '^github.com/versatile-sh/vxc/' | sort -u >"$scratch/mods"
echo "ci-modcache: $(wc -l <"$scratch/mods") modules named by a go.sum" >&2
(cd "$scratch" && xargs -P 8 -n 1 sh -c 'GOWORK=off GOFLAGS=-mod=mod go mod download "$0" 2>&1 || echo "ci-modcache: failed: go mod download $0"' <mods) | grep 'ci-modcache: failed' >"$scratch/failed" || true
[ ! -s "$scratch/failed" ] || { cat "$scratch/failed" >&2; fail=1; }
download sh -c "cd $scratch && GOWORK=off GOFLAGS=-mod=mod go mod download \
  mvdan.cc/gofumpt@v0.12.0 \
  github.com/daixiang0/gci@v0.14.0 \
  golang.org/x/tools@v0.53.0 \
  github.com/golangci/golines@v0.16.0 \
  github.com/golangci/golangci-lint/v2@v2.15.0 \
  honnef.co/go/tools@v0.8.2"
exit $fail
