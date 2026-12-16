#!/usr/bin/env bash
set -euo pipefail
guard=$(cd "$(dirname "$0")" && pwd)/ci-clean-tree.sh
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
mkdir "$tmp/repo"
cd "$tmp/repo"
git init -q
git config user.email t@t
git config user.name t
printf 'a\n' >go.work.sum
git add . && git commit -qm base
"$guard" >/dev/null || { echo "FAIL: clean tree refused" >&2; exit 1; }
printf 'b\n' >>go.work.sum
if "$guard" 2>"$tmp/err"; then echo "FAIL: a modified tracked file accepted" >&2; exit 1; fi
grep -q "go.work.sum" "$tmp/err" || { echo "FAIL: the dirty file is not named" >&2; exit 1; }
grep -q "sha1 " "$tmp/err" || { echo "FAIL: the dirty file has no hash" >&2; exit 1; }
git checkout -q -- go.work.sum
printf 'x\n' >new.txt
if "$guard" 2>/dev/null; then echo "FAIL: an untracked file accepted" >&2; exit 1; fi
rm new.txt
"$guard" >/dev/null || { echo "FAIL: restored tree refused" >&2; exit 1; }
echo "ci-clean-tree.test: ok"
