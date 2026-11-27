#!/bin/sh
set -eu
dir=${1:-.}
cd "$dir"
bad=0
for f in mise.toml $(find tools -type f \( -name '*.sh' -o -name '*.ts' \) ! -name 'golangci-parallel*' | sort); do
  hits=$(grep -nE 'golangci-lint(" *, *"| )run' "$f" || true)
  [ -n "$hits" ] || continue
  missing=$(printf '%s\n' "$hits" | grep -v -e --allow-parallel-runners || true)
  if [ -n "$missing" ]; then
    printf '%s\n' "$missing" | sed "s|^|$f:|" >&2
    bad=1
  fi
done
[ $bad = 0 ] || echo "golangci-parallel: a golangci-lint run lacks --allow-parallel-runners (it fails with 'parallel golangci-lint is running' when another run holds the lock)" >&2
exit $bad
