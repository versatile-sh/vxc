#!/usr/bin/env bash
set -euo pipefail
cd "$(git rev-parse --show-toplevel)"
dirty=$(git status --porcelain)
if [ -z "$dirty" ]; then
  echo "ci-clean-tree: the tree is clean, head $(git rev-parse --short HEAD)"
  exit 0
fi
echo "ci-clean-tree: a step changed the tree before the plan or the shard hashed it; every job must hash the committed tree" >&2
echo "$dirty" >&2
git diff --stat >&2 || true
while IFS= read -r line; do
  file=${line:3}
  [ -f "$file" ] && echo "ci-clean-tree: sha1 $(git hash-object -- "$file") $file" >&2
done <<< "$dirty"
exit 1
