#!/bin/sh
cd "$(git rev-parse --show-toplevel)" || exit 1
bad=$(git ls-files docs/benchmarks | grep -x 'docs/benchmarks/index.html')
leak=$(git grep -l 'id="scale">{' -- docs 2>/dev/null)
if [ -n "$bad$leak" ]; then
  printf 'docs/benchmarks/index.html is generated and untracked: its test counts change with every pull request that adds a test.\nTracked offenders: %s %s\n' "$bad" "$leak" >&2
  exit 1
fi
