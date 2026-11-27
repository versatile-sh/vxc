#!/usr/bin/env bash
# module-sums.sh               every module resolves outside the workspace: go mod verify and go mod tidy -diff with GOWORK=off
# module-sums.sh served X.Y.Z  after the tags are pushed: the module each vxc tag serves has the hash every go.sum of the repository holds
set -euo pipefail
cd "$(git rev-parse --show-toplevel)"
base=github.com/versatile-sh/vxc
export GOWORK=off GOPRIVATE=${GOPRIVATE-github.com/versatile-sh} GOPROXY=${GOPROXY:-direct}
mods=$(sed -n '/^use (/,/^)/p' go.work | grep -oE '\./[^ ]+' | sed 's#^\./##')
fail=0

case ${1:-check} in
check)
  for dir in $mods $(git ls-files 'tools/*/go.mod' ':!tools/vendor/**' | xargs -r -n1 dirname); do
    (cd "$dir" && go mod verify >/dev/null && go mod tidy -diff >/dev/null) || { echo "module-sums: $dir does not verify or is not tidy outside the workspace (GOWORK=off go mod verify && go mod tidy -diff)" >&2; fail=1; }
  done
  ;;
served)
  v=${2:?usage: module-sums.sh served X.Y.Z}
  scratch=$(mktemp -d)
  trap 'chmod -R u+w "$scratch"; rm -rf "$scratch"' EXIT
  export GOMODCACHE=$scratch/mod GOFLAGS=-mod=mod
  printf 'module scratch\n\ngo 1.27.3\n' >"$scratch/go.mod"
  for m in $mods; do
    [[ $m == cmd/* ]] && continue
    served=$(cd "$scratch" && go mod download -json "$base/$m@v$v")
    zip=$(sed -n 's/.*"Sum": "\(.*\)".*/\1/p' <<<"$served")
    gomod=$(sed -n 's/.*"GoModSum": "\(.*\)".*/\1/p' <<<"$served")
    [[ -n $zip && -n $gomod ]] || { echo "module-sums: $base/$m@v$v does not resolve" >&2; fail=1; continue; }
    for sum in $(git ls-files '*go.sum'); do
      grep -E "^$base/$m v$v h1:" "$sum" | grep -qvF " $zip" && { echo "module-sums: $sum holds a hash of $base/$m@v$v that the tag does not serve (serves $zip)" >&2; fail=1; }
      grep -E "^$base/$m v$v/go.mod h1:" "$sum" | grep -qvF " $gomod" && { echo "module-sums: $sum holds a go.mod hash of $base/$m@v$v that the tag does not serve (serves $gomod)" >&2; fail=1; }
    done
  done
  ;;
*) echo "usage: module-sums.sh [served X.Y.Z]" >&2; exit 2 ;;
esac
exit $fail
