#!/usr/bin/env bash
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd)
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
export GOPROXY=off GOWORK=auto
mkdir -p "$tmp"/{tools,old,kit,lint,bench}
cp "$here"/{modules,build-pins}.sh "$tmp/tools/"
cd "$tmp"
printf 'go 1.27.3\n\nuse (\n\t./kit\n\t./lint\n)\n' >go.work
printf 'go 1.27.3\n\nuse (\n\t.\n\t../kit\n)\n' >bench/go.work
printf 'module example.org/kit\n\ngo 1.27.3\n' >kit/go.mod
cp kit/go.mod old/go.mod
printf 'package kit\nconst New = 1\n' >kit/kit.go
printf 'package kit\n' >old/kit.go
for m in lint bench; do
  printf 'module example.org/%s\n\ngo 1.27.3\n\nrequire example.org/kit v0.1.0\nreplace example.org/kit v0.1.0 => ../old\n' "$m" >"$m/go.mod"
  printf 'package %s\nimport "example.org/kit"\nconst Value = kit.New\n' "$m" >"$m/use.go"
done
if tools/build-pins.sh >log 2>&1; then
  echo "FAIL: accepted calls to a missing sibling API" >&2
  exit 1
fi
for m in lint bench; do
  grep -F "build-pins: $m failed" log || { cat log >&2; exit 1; }
done
cp kit/kit.go old/kit.go
tools/build-pins.sh
echo ok
