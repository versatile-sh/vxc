#!/bin/sh

root_readers() {
  case "$1" in
    NOTICE | docs/linters-coverage.md) echo lint/coverage ;;
    docs/vxlint.schema.json) printf '%s\n' kit/config lint/rules lint/typed ;;
    docs/vxc.schema.json) printf '%s\n' fmt/config test/app ;;
    docs/configuration.md) echo lint/app ;;
    docs/vxfmt.md) echo fmt/app ;;
    docs/site/content/*.mdx) echo test/app ;;
    docs/benchmarks/history.jsonl) echo bench/measure ;;
    tools/*.patch) echo lint/typed ;;
  esac
}

root_ignored() {
  case "$1" in
    *.md | LICENSE | .gitignore | .gitattributes | .github/* | changes/* | lefthook.yml | docs/assets/* | docs/benchmarks/* | docs/site/*) return 0 ;;
  esac
  return 1
}
