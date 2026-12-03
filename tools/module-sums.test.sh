#!/usr/bin/env bash
set -euo pipefail
guard=$(cd "$(dirname "$0")" && pwd)/module-sums.sh
gosum=$(cd "$(dirname "$0")" && pwd)/release/gosum.go
tmp=$(mktemp -d)
trap 'chmod -R u+w "$tmp"; rm -rf "$tmp"' EXIT
mod=github.com/versatile-sh/vxc/b
px=$tmp/proxy/$mod/@v
mkdir -p "$px"
python3 -I - "$px" "$mod" <<'PY'
import sys, zipfile
px, mod = sys.argv[1], sys.argv[2]
gomod = "module %s\n\ngo 1.27.3\n" % mod
open(px + "/v1.0.0.mod", "w").write(gomod)
open(px + "/v1.0.0.info", "w").write('{"Version":"v1.0.0","Time":"2026-11-01T00:00:00Z"}')
open(px + "/list", "w").write("v1.0.0\n")
with zipfile.ZipFile(px + "/v1.0.0.zip", "w") as z:
    z.writestr("%s@v1.0.0/go.mod" % mod, gomod)
    z.writestr("%s@v1.0.0/b.go" % mod, "package b\n")
PY
export GOPROXY=file://$tmp/proxy GOPRIVATE= GOSUMDB=off GOMODCACHE=$tmp/cache GOFLAGS=-mod=mod
repo=$tmp/repo
mkdir -p "$repo/b" "$repo/c"
cd "$repo"
git init -q
git config user.email t@t
git config user.name t
printf 'go 1.27.3\n\nuse (\n\t./b\n)\n' >go.work
printf 'module %s\n\ngo 1.27.3\n' "$mod" >b/go.mod
printf 'package b\n' >b/b.go
printf 'module example.com/c\n\ngo 1.27.3\n' >c/go.mod
git add . && git commit -qm base
"$guard" || { echo "FAIL: a verified and tidy module refused" >&2; exit 1; }
printf 'github.com/x/y v1.0.0 h1:AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=\n' >b/go.sum
if "$guard" 2>/dev/null; then echo "FAIL: a go.sum that tidy would change was accepted" >&2; exit 1; fi
rm b/go.sum
served=$(cd "$tmp" && printf 'module scratch\n\ngo 1.27.3\n' >go.mod && go mod download -json "$mod@v1.0.0")
zip=$(sed -n 's/.*"Sum": "\(.*\)".*/\1/p' <<<"$served")
gomod=$(sed -n 's/.*"GoModSum": "\(.*\)".*/\1/p' <<<"$served")
printf '%s v1.0.0 %s\n%s v1.0.0/go.mod %s\n' "$mod" "$zip" "$mod" "$gomod" >c/go.sum
git add -A
"$guard" served 1.0.0 || { echo "FAIL: the hashes the tag serves were refused" >&2; exit 1; }
printf '%s v1.0.0 h1:AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=\n%s v1.0.0/go.mod %s\n' "$mod" "$mod" "$gomod" >c/go.sum
git add -A
if "$guard" served 1.0.0 2>/dev/null; then echo "FAIL: a go.sum hash the tag does not serve was accepted" >&2; exit 1; fi
printf '%s v1.0.0 %s\n%s v1.0.0/go.mod h1:AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=\n' "$mod" "$zip" "$mod" >c/go.sum
git add -A
if "$guard" served 1.0.0 2>/dev/null; then echo "FAIL: a go.mod hash the tag does not serve was accepted" >&2; exit 1; fi

work=$tmp/gosum
mkdir -p "$work" "$tmp/root/sub"
cp "$gosum" "$work/main.go"
printf 'module gosum\n\ngo 1.27.3\n\nrequire golang.org/x/mod v0.43.0\n' >"$work/go.mod"
(cd "$work" && GOWORK=off GOPROXY=https://proxy.golang.org GOFLAGS=-mod=mod GOPRIVATE= GOMODCACHE=$GOMODCACHE go build -o gosum .)
printf 'module m\n\ngo 1.27.3\n' >"$tmp/root/sub/go.mod"
printf 'Licence text\n' >"$tmp/root/LICENSE"
with_root=$("$work/gosum" example.com/m v1.0.0 "$tmp/root/sub" "$tmp/root")
without=$("$work/gosum" example.com/m v1.0.0 "$tmp/root/sub" "$tmp/none")
cp "$tmp/root/LICENSE" "$tmp/root/sub/LICENSE"
own=$("$work/gosum" example.com/m v1.0.0 "$tmp/root/sub" "$tmp/none")
[ "$with_root" = "$own" ] || { echo "FAIL: gosum does not hash the root LICENSE of a module without one" >&2; exit 1; }
[ "$with_root" != "$without" ] || { echo "FAIL: gosum ignores LICENSE" >&2; exit 1; }
echo ok
