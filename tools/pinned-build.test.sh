#!/usr/bin/env bash
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd)
tmp=$(mktemp -d)
trap 'chmod -R u+w "$tmp"; rm -rf "$tmp"' EXIT
base=github.com/versatile-sh/vxc
export GOSUMDB=off GOPRIVATE= GOMODCACHE=$tmp/cache GOFLAGS=-modcacherw GOPROXY=off
repo=$tmp/repo
mkdir -p "$repo/a" "$repo/b"
cd "$repo"
git init -q
git config user.email t@t
git config user.name t
printf 'go 1.27.3\n\nuse (\n\t./a\n\t./b\n)\n' >go.work
printf 'module %s/a\n\ngo 1.27.3\n' "$base" >a/go.mod
printf 'package a\n\nfunc A() int { return 2 }\n' >a/a.go
printf 'module %s/b\n\ngo 1.27.3\n\nrequire %s/a v0.1.0\n' "$base" "$base" >b/go.mod
printf 'package b\n\nimport "%s/a"\n\nfunc B() int { return a.A() }\n' "$base" >b/b.go
git add . && git commit -qm base
git tag a/v0.1.0
guard=$here/pinned-build.sh
"$guard" 2>/dev/null || { echo "FAIL: a module that builds against the tag it requires was refused" >&2; exit 1; }
printf 'package a\n\nfunc New() int { return 3 }\n' >a/new.go
sed -i 's/a.A()/a.New()/' b/b.go
git add -A && git commit -qm "use a symbol newer than the tag"
if "$guard" 2>/dev/null; then echo "FAIL: a module that uses a symbol its required tag lacks was accepted" >&2; exit 1; fi
sha=$(git rev-parse HEAD)
printf 'module %s/b\n\ngo 1.27.3\n\nrequire %s/a v0.1.1-0.20261212000000-%s\n' "$base" "$base" "${sha:0:12}" >b/go.mod
git add -A && git commit -qm "require the commit"
"$guard" 2>/dev/null || { echo "FAIL: a module that requires the commit with the symbol was refused" >&2; exit 1; }
mkdir -p 0c
printf 'module %s/0c\n\ngo 1.27.3\n' "$base" >0c/go.mod
printf 'package c\n' >0c/c.go
sed -i 's#\t./b#\t./b\n\t./0c#' go.work
printf 'module %s/b\n\ngo 1.27.3\n\nrequire (\n\t%s/0c v0.9.9\n\t%s/a v0.1.1-0.20261212000000-%s\n)\n' "$base" "$base" "$base" "${sha:0:12}" >b/go.mod
git add -A && git commit -qm "require a tag that does not exist, not last"
if "$guard"; then echo "FAIL: a require with no commit or tag was accepted" >&2; exit 1; fi
git reset -q --hard HEAD~1
"$guard" 2>/dev/null || { echo "FAIL: setup, the guard refused a good tree" >&2; exit 1; }
stub=$tmp/stub
mkdir -p "$stub"
stubbed() {
  local name=$1 cond=$2 real
  real=$(command -v "$name")
  printf '#!/bin/sh\nif %s; then exit 1; fi\nexec %s "$@"\n' "$cond" "$real" >"$stub/$name"
  chmod +x "$stub/$name"
  if PATH=$stub:$PATH "$guard" 2>/dev/null; then echo "FAIL: the guard passed while $name failed" >&2; exit 1; fi
  rm -f "$stub/$name"
}
stubbed go '[ "$1" = mod ] && [ "$2" = edit ] && [ "$3" = -json ]'
stubbed go '[ "$1" = mod ] && [ "$2" = edit ] && [ "$3" = -replace ]'
stubbed jq 'true'
stubbed git '[ "$1" = archive ]'
stubbed tar '[ "$1" = -x ]'
chmod 000 b/b.go
if "$guard" 2>/dev/null; then chmod 644 b/b.go; echo "FAIL: the guard passed while a tracked file could not be read" >&2; exit 1; fi
chmod 644 b/b.go
"$guard" 2>/dev/null || { echo "FAIL: the guard refused the tree once the file was readable again" >&2; exit 1; }
echo ok
