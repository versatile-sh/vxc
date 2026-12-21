#!/usr/bin/env bash
# workspace-replaces.sh   go.work and bench/go.work replace every vxc module version a go.mod of theirs requires: without the replace a build
# with a cold module cache clones this repository, and parallel go commands break each other's clone ("shallow file has changed")
set -euo pipefail
cd "${1:-$(dirname "$0")/..}"
base=github.com/versatile-sh/vxc
fail=0
for work in go.work bench/go.work; do
  dir=$(dirname "$work")
  for m in $(sed -n '/^use (/,/^)/p' "$work" | grep -oE '\.[^ ]*' | sort -u); do
    while read -r path version; do
      grep -qF "$path $version => " "$work" || { echo "workspace-replaces: $work does not replace $path $version, required by $dir/$m/go.mod" >&2; fail=1; }
    done < <(sed -nE "s#^(\t|require )($base/[^ ]+) (v[^ ]+)( // indirect)?\$#\2 \3#p" "$dir/$m/go.mod")
  done
done
exit $fail
