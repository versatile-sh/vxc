#!/usr/bin/env bash
set -uo pipefail

graph_cmd=${COLD_GRAPH_CMD:-mise exec -- go list -deps -f '{{if not .Standard}}{{if .Module}}{{.Dir}}|{{.Module.Dir}}{{end}}{{end}}' ./test/cmd/vxtest}
files=$(cat)
if ! graph=$(eval "$graph_cmd"); then
  echo true
  exit 0
fi
here=${COLD_ROOT:-$PWD}
here=${here%/}

rel() {
  case "$1" in
    "$here") echo "." ;;
    "$here"/*) echo "${1#"$here"/}" ;;
  esac
}

dirs=()
roots=()
while IFS='|' read -r dir mod; do
  [ -n "$dir" ] || continue
  d=$(rel "$dir")
  m=$(rel "$mod")
  [ -z "$d" ] || dirs+=("$d")
  [ -z "$m" ] || roots+=("$m")
done <<<"$graph"

prefixes=(parser/ tools/vxtest-cold tools/cold-trigger .github/actions/setup/)
exact=(go.work go.work.sum mise.toml .github/workflows/ci.yml .github/workflows/vxtest-cold-budget.yml)
for d in "${dirs[@]}"; do
  if [ "$d" = "." ]; then exact+=("."); else prefixes+=("$d/"); fi
done
for r in "${roots[@]}"; do
  if [ "$r" = "." ]; then exact+=(go.mod go.sum); else exact+=("$r/go.mod" "$r/go.sum"); fi
done

cold=false
while IFS= read -r f; do
  [ -n "$f" ] || continue
  for e in "${exact[@]}"; do [ "$f" = "$e" ] && cold=true; done
  for p in "${prefixes[@]}"; do case "$f" in "$p"*) cold=true ;; esac; done
  for d in "${dirs[@]}"; do [ "$d" = "." ] && case "$f" in */*) ;; *.go) cold=true ;; esac; done
done <<<"$files"
echo "$cold"
