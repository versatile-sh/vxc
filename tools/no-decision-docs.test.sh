#!/usr/bin/env bash
set -euo pipefail
guard=$(cd "$(dirname "$0")" && pwd)/no-decision-docs.sh
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
cd "$tmp"
git init -q
git config user.email t@t
git config user.name t
mkdir docs
printf '# Guide\n\nHow to use it.\n' >docs/guide.md
git add . && git commit -qm base
"$guard" || { echo "FAIL: product doc refused" >&2; exit 1; }
for body in '# ADR-0001: a choice' '# Design\n\n## Decision\n' '# Design\n\nStatus: **Accepted**; shipped.\n'; do
  printf "$body" >docs/design.md
  git add docs/design.md
  if "$guard" 2>/dev/null; then echo "FAIL: decision doc accepted: $body" >&2; exit 1; fi
  git rm -qf docs/design.md
done
echo ok
