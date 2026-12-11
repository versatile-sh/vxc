#!/usr/bin/env bash
set -u
tool=$(cd "$(dirname "$0")" && pwd)/cold-trigger.sh
fail=0
export COLD_ROOT=/r
graph='/r/test/app|/r/test
/r/kit/cache|/r/kit
/r/parser/scan|/r/parser
/usr/lib/go/src/x|'
check() {
  name=$1 want=$2 files=$3 cmd=${4:-}
  if [ -z "$cmd" ]; then export COLD_GRAPH_CMD="printf '%s\n' '$graph'"; else export COLD_GRAPH_CMD=$cmd; fi
  got=$(printf '%s\n' "$files" | "$tool")
  [ "$got" = "$want" ] || { echo "FAIL $name: got $got, want $want" >&2; fail=1; }
}
check dep-package true 'test/app/run.go'
check kit-dep true 'kit/cache/x.go'
check testdata-under-dep true 'test/app/testdata/a'
check parser true 'parser/scan/a.go'
check go-work true 'go.work'
check go-work-sum true 'go.work.sum'
check mise true 'mise.toml'
check setup-action true '.github/actions/setup/action.yml'
check module-gosum true 'kit/go.sum'
check workflow true '.github/workflows/vxtest-cold-budget.yml'
check own-script true 'tools/cold-trigger.sh'
check doc-only false 'docs/README.md'
check unrelated-module false 'lint/app/x.go'
check docs-and-code-mixed true 'docs/a.md
test/app/run.go'
check empty false ''
check path-with-space-in-dep true 'test/app/a b.go'
check path-with-space-elsewhere false 'docs/a b.md'
rootgraph='/r|/r
/r/kit/cache|/r/kit'
check root-gomod true 'go.mod' "printf '%s\n' '$rootgraph'"
check root-gosum true 'go.sum' "printf '%s\n' '$rootgraph'"
check root-package-file true 'main.go' "printf '%s\n' '$rootgraph'"
check root-package-doc false 'README.md' "printf '%s\n' '$rootgraph'"
check root-package-subdir-unrelated false 'lint/a.go' "printf '%s\n' '$rootgraph'"
check go-list-fails true 'docs/README.md' 'false'
exit $fail
