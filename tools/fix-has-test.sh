#!/bin/sh
set -eu
strict=0; [ "${1:-}" = --strict ] && { strict=1; shift; }
base=${1:-$(git merge-base HEAD origin/main)}
branch=$(git branch --show-current)
subjects=$(git log --format=%s "$base..HEAD")
case "$branch" in *fix*) fix=1 ;; *) fix=0 ;; esac
printf '%s\n' "$subjects" | grep -Eq '^(turbo(\([^)]*\))?: )?fix(\(|:| )' && fix=1
[ $fix = 1 ] || exit 0
guards='(_test\.go|\.test\.tsx?|/testdata/|^bench/conformance/scenarios/|^docs/benchmarks/scenarios\.json|^\.config/lint/|^vxc\.yml$|^docs/site/scripts/check-|^tools/.*\.sh|^mise\.toml|^lefthook\.yml)'
git diff --name-only "$base" HEAD | grep -Eq "$guards" && exit 0
echo "fix-has-test: this is a fix, but it adds or changes no test, scenario, lint rule or check; add the one that fails without the fix" >&2
[ $strict = 0 ]
