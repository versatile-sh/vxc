#!/usr/bin/env bash
set -euo pipefail
cd "$(git rev-parse --show-toplevel)"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

tools/ci-shards.sh check 2>"$tmp/ok" || { cat "$tmp/ok" >&2; echo "ci-shards.test: the committed shards do not hold every package exactly once" >&2; exit 1; }

expect_fail() {
  local name=$1 want=$2
  if CI_SHARDS_SPEC=$tmp/spec tools/ci-shards.sh check 2>"$tmp/err"; then echo "ci-shards.test: $name: check passed" >&2; exit 1; fi
  grep -q "$want" "$tmp/err" || { cat "$tmp/err" >&2; echo "ci-shards.test: $name: no '$want' in the error" >&2; exit 1; }
}

grep -v '^lint-rest ' .github/test-shards.txt >"$tmp/spec"
expect_fail "package in no shard" "in no shard"

{ cat .github/test-shards.txt; echo "again kit/..."; } >"$tmp/spec"
expect_fail "pattern listed twice" "pattern listed twice"

{ cat .github/test-shards.txt; echo "ghost lint/nothere"; } >"$tmp/spec"
expect_fail "shard with no package" "shards with no package: ghost"

{ cat .github/test-shards.txt; echo "across kit/load"; echo "across bench/app"; } >"$tmp/spec"
expect_fail "shard across two suites" "shards spanning two suites: across"

echo "ci-shards.test: ok"
