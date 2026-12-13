#!/usr/bin/env bash
set -euo pipefail
cd "$(git rev-parse --show-toplevel)"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

cat >"$tmp/parallel" <<'EOS'
#!/bin/sh
echo "jobs $1"
shift
for spec in "$@"; do printf '%s\n' "$spec"; done
EOS
chmod +x "$tmp/parallel"

lane() { CI_PARALLEL=$tmp/parallel CI_GO=${CI_GO:-true} tools/ci-lanes.sh "$1"; }

want() {
  local name=$1 out=$2 s
  shift 2
  for s in "$@"; do
    grep -qF -- "$s" <<<"$out" || { echo "ci-lanes.test: $name lane no longer runs: $s" >&2; exit 1; }
  done
}
absent() {
  local name=$1 out=$2 s
  shift 2
  for s in "$@"; do
    ! grep -qF -- "$s" <<<"$out" || { echo "ci-lanes.test: $name lane runs $s with no Go code reached" >&2; exit 1; }
  done
}

a=$(lane lint-a)
want lint-a "$a" "jobs 2" "fmt:check" "-typed govet -no-config ." "-tags parity ." "-tags parity,history ./internal/paritytest" "-tags replay ." "mise run directives" "mise run debug:off" "mise run bite" ".bin/vxlint -full-parse -config vxc.yml"

b=$(lane lint-b)
want lint-b "$b" "jobs 2" "vlint golangci -out .config/lint -check" "vlint ./kit/... ./lint/... ./fmt/... ./parser/... ./test/..." "../.config/lint/.golangci.yml ./..." ".golangci-complexity.yml" "cd bench && vlint ./..."

c=$(lane checks)
want checks "$c" "jobs 3" "tools/no-binaries.sh" "tools/golangci-parallel.sh" "tools/no-decision-docs.sh" "tools/ci-shards.test.sh" "node readme-lint.mjs" "verdicts.mjs --check" "report:check" "verdicts.mjs --floor --report" "site:drift" "site:check" "changes:check" "mise run semgrep" "mise run licence" "guards:test" "mise run standalone" "build:all" "ci-shards.sh rest"

n=$(CI_GO=false lane checks)
want "checks without Go" "$n" "tools/no-binaries.sh" "tools/golangci-parallel.sh" "tools/no-decision-docs.sh" "tools/ci-shards.test.sh" "node readme-lint.mjs" "mise run semgrep" "mise run licence"
absent "checks without Go" "$n" "guards:test" "mise run standalone" "build:all" "ci-shards.sh rest"

if tools/ci-lanes.sh nothing 2>/dev/null; then echo "ci-lanes.test: an unknown lane ran" >&2; exit 1; fi

echo "ci-lanes.test: ok"
