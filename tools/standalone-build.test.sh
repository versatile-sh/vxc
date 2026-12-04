#!/usr/bin/env bash
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd)
tmp=$(mktemp -d)
trap 'chmod -R u+w "$tmp"; rm -rf "$tmp"' EXIT
base=github.com/versatile-sh/vxc
dep=example.com/dep
px=$tmp/proxy/$dep/@v
mkdir -p "$px"
python3 -I - "$px" "$dep" <<'PY'
import sys, zipfile
px, mod = sys.argv[1], sys.argv[2]
gomod = "module %s\n\ngo 1.27.3\n" % mod
open(px + "/v1.0.0.mod", "w").write(gomod)
open(px + "/v1.0.0.info", "w").write('{"Version":"v1.0.0","Time":"2026-11-01T00:00:00Z"}')
open(px + "/list", "w").write("v1.0.0\n")
with zipfile.ZipFile(px + "/v1.0.0.zip", "w") as z:
    z.writestr("%s@v1.0.0/go.mod" % mod, gomod)
    z.writestr("%s@v1.0.0/dep.go" % mod, "package dep\n\nfunc Old() int { return 1 }\n")
PY
export STANDALONE_UPSTREAM=file://$tmp/proxy,https://proxy.golang.org GOPROXY=file://$tmp/proxy,https://proxy.golang.org GOSUMDB=off GOPRIVATE= GOMODCACHE=$tmp/cache GOFLAGS=-modcacherw
repo=$tmp/repo
mkdir -p "$repo/a" "$repo/b" "$repo/dep"
cd "$repo"
git init -q
git config user.email t@t
git config user.name t
printf 'go 1.27.3\n\nuse (\n\t./a\n\t./b\n)\n\nreplace (\n\t%s/a v0.1.0 => ./a\n\t%s v1.0.0 => ./dep\n)\n' "$base" "$dep" >go.work
printf 'module %s/a\n\ngo 1.27.3\n' "$base" >a/go.mod
printf 'package a\n\nfunc A() int { return 2 }\n' >a/a.go
printf 'module %s\n\ngo 1.27.3\n' "$dep" >dep/go.mod
printf 'package dep\n\nfunc Old() int { return 1 }\n\nfunc New() int { return 3 }\n' >dep/dep.go
printf 'module %s/b\n\ngo 1.27.3\n\nrequire (\n\t%s/a v0.1.0\n\t%s v1.0.0\n)\n' "$base" "$base" "$dep" >b/go.mod
printf 'package b\n\nimport (\n\t"%s"\n\t"%s/a"\n)\n\nfunc B() int { return a.A() + dep.Old() }\n' "$dep" "$base" >b/b.go
git add . && git commit -qm base
guard=$here/standalone-build.sh
mkdir -p tools/release
cp "$here/release/gosum.go" tools/release/gosum.go
git add . && git commit -qm gosum
"$guard" 2>/dev/null || { echo "FAIL: modules that build outside the workspace, one through a sibling not tagged yet, were refused" >&2; exit 1; }
sed -i 's/dep.Old()/dep.New()/' b/b.go
git add -A
if "$guard" 2>/dev/null; then echo "FAIL: a module that builds only through a go.work replace was accepted" >&2; exit 1; fi
sed -i 's/dep.New()/dep.Old()/' b/b.go
printf 'package b\n\nimport "%s/a"\n\nfunc C() string { return a.Missing() }\n' "$base" >b/c.go
git add -A
if "$guard" 2>/dev/null; then echo "FAIL: a module that does not compile against its sibling was accepted" >&2; exit 1; fi
echo ok
