#!/bin/sh
set -eu
cd "$(git rev-parse --show-toplevel)"
base=${1:-$(git merge-base HEAD origin/main)}
test -r docs/site/scripts/generate.inputs
git diff --name-only "$base" HEAD | grep -Eq -f docs/site/scripts/generate.inputs || exit 0
cd docs/site
bun install --frozen-lockfile --silent
bun run generate
if ! git diff --quiet -- content || [ -n "$(git status --porcelain -- content)" ]; then
  echo "site:drift: this branch changes a source of docs/site/content but not the pages generated from it; commit what 'bun run generate' wrote and translate it with 'bun scripts/i18n.ts'" >&2
  git status --short -- content >&2
  exit 1
fi
