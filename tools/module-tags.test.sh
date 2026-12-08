#!/usr/bin/env bash
set -euo pipefail
guard=$(cd "$(dirname "$0")" && pwd)/module-tags.sh
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
base=github.com/versatile-sh/vxc
cd "$tmp"
git init -q
git config user.email t@t
git config user.name t
mkdir -p a b tools/c a/testdata/x tools/vendor/v
printf 'module %s/a\n\ngo 1.27.3\n' "$base" >a/go.mod
printf 'module %s/b\n\ngo 1.27.3\n\nrequire %s/a v1.2.0\n' "$base" "$base" >b/go.mod
printf 'module %s/tools/c\n\ngo 1.27.3\n\nrequire %s/a v1.3.0\n\nreplace %s/a => ../../a\n' "$base" "$base" "$base" >tools/c/go.mod
printf 'module example.com/x\n\ngo 1.27.3\n\nrequire %s/a v9.9.9\n' "$base" >a/testdata/x/go.mod
printf 'module example.com/v\n\ngo 1.27.3\n\nrequire %s/a v9.9.8\n' "$base" >tools/vendor/v/go.mod
git add . && git commit -qm base

if out=$("$guard" 2>&1); then echo "FAIL: a required version with no tag was accepted" >&2; exit 1; fi
grep -qF "b/go.mod requires $base/a v1.2.0: no tag a/v1.2.0" <<<"$out" || { echo "FAIL: the missing tag is not named: $out" >&2; exit 1; }
if grep -qE "tools/c|v9\.9\." <<<"$out"; then echo "FAIL: a locally replaced, testdata or vendored require was checked: $out" >&2; exit 1; fi

git tag a/v1.1.0
if "$guard" >/dev/null 2>&1; then echo "FAIL: a tag of another version was accepted" >&2; exit 1; fi
git tag a/v1.2.0
"$guard" || { echo "FAIL: a tagged version was refused" >&2; exit 1; }

printf 'module %s/b\n\ngo 1.27.3\n\nrequire %s/a v1.2.1-0.20261208031444-b87d4c598d33\n' "$base" "$base" >b/go.mod
"$guard" || { echo "FAIL: a pseudo-version was refused" >&2; exit 1; }

git init -q --bare "$tmp/remote.git"
git remote add origin "$tmp/remote.git"
git push -q origin HEAD:refs/heads/main
printf 'module %s/b\n\ngo 1.27.3\n\nrequire %s/a v1.2.0\n' "$base" "$base" >b/go.mod
if "$guard" --remote origin >/dev/null 2>&1; then echo "FAIL: a tag the remote does not have was accepted" >&2; exit 1; fi
git push -q origin a/v1.2.0
"$guard" --remote origin || { echo "FAIL: a tag the remote has was refused" >&2; exit 1; }
echo "module-tags.test: ok"
