#!/usr/bin/env bash
set -uo pipefail

graph_cmd=${COLD_GRAPH_CMD:-mise exec -- go list -deps -f '{{if not .Standard}}{{if .Module}}{{.Dir}}|{{.Module.Dir}}{{end}}{{end}}' ./test/cmd/vxtest}
files=$(cat)
if ! graph=$(eval "$graph_cmd"); then
  echo true
  exit 0
fi
here=${COLD_ROOT:-$PWD}
rel=$(sed "s|$here/||g" <<<"$graph")
dirs=$(awk -F'|' 'substr($1,1,1) != "/" && $1 != "" {print $1}' <<<"$rel" | sort -u)
roots=$(awk -F'|' 'substr($2,1,1) != "/" && $2 != "" {print $2}' <<<"$rel" | sort -u)
prefixes=$(for d in $dirs; do printf '%s/\n' "$d"; done; printf 'parser/\ntools/vxtest-cold\ntools/cold-trigger\n.github/actions/setup/\n')
exact=$(for r in $roots; do printf '%s/go.mod\n%s/go.sum\n' "$r" "$r"; done; printf 'go.work\ngo.work.sum\nmise.toml\n.github/workflows/ci.yml\n.github/workflows/vxtest-cold-budget.yml\n')
cold=false
while IFS= read -r f; do
  [ -n "$f" ] || continue
  grep -qxF "$f" <<<"$exact" && cold=true
  while IFS= read -r p; do case "$f" in "$p"*) cold=true ;; esac; done <<<"$prefixes"
done <<<"$files"
echo "$cold"
