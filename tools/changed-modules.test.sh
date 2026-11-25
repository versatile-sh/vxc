#!/bin/sh
set -eu
tool=$(cd "$(dirname "$0")" && pwd)/changed-modules.sh
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
cd "$tmp"
mkdir base mid top solo
printf 'module example.com/base\n\ngo 1.21\n' >base/go.mod
printf 'module example.com/mid\n\ngo 1.21\n\nrequire example.com/base v0.0.0\n' >mid/go.mod
printf 'module example.com/top\n\ngo 1.21\n\nrequire (\n\texample.com/mid v0.0.0 // indirect\n)\n' >top/go.mod
printf 'module example.com/solo\n\ngo 1.21\n' >solo/go.mod
mkdir -p vendor/dep
printf 'go 1.21\n\nuse (\n\t./base\n\t./mid\n\t./solo\n\t./top\n)\n\nreplace example.com/dep v0.1.0 => ./vendor/dep\n' >go.work
expect() {
  got=$(printf '%s\n' "$2" | "$tool" "$tmp" | tr '\n' ' ')
  [ "$got" = "$3" ] || { echo "FAIL $1: got '$got', want '$3'" >&2; exit 1; }
}
expect docs-only 'README.md
docs/a.md' ''
expect leaf 'top/x.go' 'top '
expect solo 'solo/x.go' 'solo '
expect dependents 'base/x.go' 'base mid top '
expect middle 'mid/x.go' 'mid top '
expect workfile 'go.work' 'base mid solo top '
expect replaced 'vendor/dep/x.go' 'base mid solo top '
