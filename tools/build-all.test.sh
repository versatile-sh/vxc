#!/bin/sh
set -eu
guard=$(cd "$(dirname "$0")" && pwd)/build-all.sh
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
cd "$tmp"
git init -q -b main
git config user.email t@t
git config user.name t
mkdir m1 m2
printf 'module example.com/m1\n\ngo 1.21\n' >m1/go.mod
printf 'module example.com/m2\n\ngo 1.21\n' >m2/go.mod
printf 'go 1.21\n\nuse (\n\t./m1\n\t./m2\n)\n' >go.work
printf 'package m1\n\nfunc Helper() int { return 1 }\n' >m1/m1.go
printf 'package m2\n' >m2/m2.go
git add . && git commit -qm base
git switch -q -c adds-user
printf 'package m2\n\nimport "example.com/m1"\n\nfunc Use() int { return m1.Helper() }\n' >m2/use.go
git add . && git commit -qm "m2 uses Helper"
git switch -q main
git switch -q -c drops-helper
git rm -q m1/m1.go
printf 'package m1\n' >m1/m1.go
git add . && git commit -qm "m1 drops Helper"
for b in adds-user drops-helper; do
  git switch -q "$b"
  "$guard" || { echo "FAIL: $b alone was refused" >&2; exit 1; }
done
git switch -q adds-user
git merge -q --no-edit drops-helper
if "$guard" 2>/dev/null; then echo "FAIL: the merge of two branches that each build was accepted" >&2; exit 1; fi
echo ok
