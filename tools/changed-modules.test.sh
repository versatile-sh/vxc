#!/bin/sh
set -eu
tool=$(cd "$(dirname "$0")" && pwd)/changed-modules.sh
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
cd "$tmp"
mkdir base mid top solo
printf 'module example.com/base\n\ngo 1.21\n' >base/go.mod
printf 'module example.com/mid\n\ngo 1.21\n\nrequire example.com/base v0.0.0\n' >mid/go.mod
printf 'module example.com/top\n\ngo 1.21\n\nrequire (\n\texample.com/mid v0.0.0 // indirect\n)\n' >top/go.mod
printf 'module example.com/solo\n\ngo 1.21\n' >solo/go.mod
mkdir -p vendor/dep
printf 'go 1.21\n\nuse (\n\t./base\n\t./mid\n\t./solo\n\t./top\n)\n\nreplace example.com/dep v0.1.0 => ./vendor/dep\n' >go.work
expect() {
  got=$(printf '%s\n' "$2" | "$tool" "$tmp" | tr '\n' ' ')
  [ "$got" = "$3" ] || { echo "FAIL $1: got '$got', want '$3'" >&2; exit 1; }
}
expect docs-only 'README.md
docs/a.md' ''
expect leaf 'top/x.go' 'top '
expect solo 'solo/x.go' 'solo '
expect dependents 'base/x.go' 'base mid top '
expect middle 'mid/x.go' 'mid top '
expect workfile 'go.work' 'base mid solo top '
expect replaced 'vendor/dep/x.go' 'base mid solo top '
mkdir -p "$tmp/real"
cd "$tmp/real"
for m in kit lint fmt test; do
  mkdir "$m"
  printf 'module example.com/%s\n\ngo 1.21\n' "$m" >"$m/go.mod"
done
mkdir bench
printf 'module example.com/bench\n\ngo 1.21\n' >bench/go.mod
printf 'go 1.21\n\nuse (\n\t.\n\t../fmt\n\t../kit\n\t../lint\n\t../test\n)\n' >bench/go.work
printf 'module example.com/test\n\ngo 1.21\n\nrequire example.com/lint v0.0.0\n' >test/go.mod
printf 'go 1.21\n\nuse (\n\t./fmt\n\t./kit\n\t./lint\n\t./test\n)\n' >go.work
tmp="$tmp/real"
expect notice NOTICE 'lint test '
expect coverage-doc docs/linters-coverage.md 'lint test '
expect lint-schema docs/vxlint.schema.json 'kit lint test '
expect fmt-schema docs/vxc.schema.json 'fmt test '
expect configuration-doc docs/configuration.md 'lint test '
expect vxfmt-doc docs/vxfmt.md 'fmt '
expect site-page docs/site/content/docs/guide/x.mdx 'test '
expect history docs/benchmarks/history.jsonl 'bench '
expect bench-only bench/conformance/load.go 'bench '
expect bench-go-work bench/go.work 'bench '
expect patch tools/staticcheck-x.patch 'lint test '
expect unmapped-root-file docs/other.json 'bench fmt kit lint test '
expect unmapped-tool tools/other.sh 'bench fmt kit lint test '
expect lint-config .config/lint/.golangci.yml 'bench fmt kit lint test '
expect mapped-and-ignored 'docs/vxfmt.md
README.md' 'fmt '
expect ignored-set 'README.md
LICENSE
docs/site/app/x.tsx
docs/benchmarks/index.html
changes/1-x.md' ''
