#!/usr/bin/env bash
set -euo pipefail
root=$(cd "$(dirname "$0")" && pwd)
gl=${GOLANGCI_LINT:-golangci-lint}
"$gl" --version | grep -q 'version 2.15.0 ' || { echo "golangci-lint 2.15.0 required (set GOLANGCI_LINT)" >&2; exit 2; }
for case in "$root"/*/; do
  name=$(basename "$case")
  [ $# -gt 0 ] && [[ " $* " != *" $name "* ]] && continue
  tmp=$(mktemp -d)
  cfg=$(mktemp -d)
  cache=$(mktemp -d)
  cp "$case/.golangci.yml" "$cfg/.golangci.yml"
  (cd "$case" && find . -type f ! -name expected.txt ! -name expected.stderr ! -name exit ! -name .golangci.yml | while read -r f; do
    dest=${f#./}
    case $dest in *.go.txt | *go.mod.txt) dest=${dest%.txt} ;; esac
    mkdir -p "$tmp/$(dirname "$dest")"
    cp "$f" "$tmp/$dest"
  done)
  set +e
  (cd "$tmp" && NO_COLOR=1 GOWORK=off GOFLAGS=-mod=mod GOPROXY=off GOLANGCI_LINT_CACHE=$cache "$gl" run -c "$cfg/.golangci.yml" --allow-parallel-runners --max-issues-per-linter 0 --max-same-issues 0 --output.text.path stdout --output.text.print-issued-lines=false --show-stats=false --path-mode=abs ./... >"$cfg/.out" 2>"$cfg/.err")
  code=$?
  set -e
  norm() { sed -e "s#$tmp/##g" -e "s#$tmp#<dir>#g" -e "s#$cfg/##g" -e 's#goroutine [0-9]* \[running\]:.*#<stack trace omitted>#' "$1"; }
  norm "$cfg/.out" >"$case/expected.txt"
  norm "$cfg/.err" >"$case/expected.stderr"
  printf '%s\n' "$code" >"$case/exit"
  printf '=== %s (exit %s)\n' "$name" "$code"
  cat "$case/expected.txt"
  [ "$code" -ge 3 ] && cat "$case/expected.stderr"
  rm -rf "$tmp" "$cfg" "$cache"
done
