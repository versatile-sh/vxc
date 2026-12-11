#!/usr/bin/env bash
set -euo pipefail

repo=$1
sha=${2:-}
runs=${3:-3}
vxtest=${VXTEST:?path of the vxtest binary}
out=${OUT:?directory for the results}
work=$(mktemp -d)
src=$work/src
mkdir -p "$out"

git clone -q "https://github.com/$repo" "$src"
[ -z "$sha" ] || git -C "$src" checkout -q "$sha"
(cd "$src" && go mod download 2>/dev/null || true)

name=${repo//\//_}
measure() {
  local tag=$1 i=$2
  shift 2
  local cache=$work/cache-$tag-$i
  mkdir -p "$cache"
  local t0 t1
  t0=$(date +%s.%N)
  (cd "$src" && env GOCACHE="$cache/go" XDG_CACHE_HOME="$cache/xdg" VXTEST_CACHE="$cache/vx" \
    /usr/bin/time -f '%U %S %M' -o "$cache/time" "$@" >"$cache/out.json" 2>"$cache/err.txt") || true
  t1=$(date +%s.%N)
  read -r user sys rss <"$cache/time" || { user=0; sys=0; rss=0; }
  jq -r 'select(.Action=="pass" or .Action=="fail" or .Action=="skip") | "\(.Package) \(.Test // "-") \(.Action)"' "$cache/out.json" 2>/dev/null | LC_ALL=C sort -u >"$out/$name-$tag-$i.results"
  printf '%s %s %s %s %s %s\n' "$repo" "$tag" "$i" "$(echo "$t1 - $t0" | bc -l)" "$(echo "$user + $sys" | bc -l)" "$rss" >>"$out/times.txt"
  rm -rf "$cache/go"
}

for i in $(seq 1 "$runs"); do
  if [ $((i % 2)) -eq 1 ]; then order="go vx"; else order="vx go"; fi
  for tag in $order; do
    if [ "$tag" = go ]; then
      measure go "$i" go test -count=1 -json ./...
    else
      measure vx "$i" "$vxtest" --all --no-config --trace "$out/$name-trace-$i.json" -- -count=1 -json
    fi
  done
done

for i in $(seq 1 "$runs"); do
  if diff -q "$out/$name-go-$i.results" "$out/$name-vx-$i.results" >/dev/null; then
    echo "$repo $i parity same" >>"$out/parity.txt"
  else
    echo "$repo $i parity DIFF" >>"$out/parity.txt"
    diff "$out/$name-go-$i.results" "$out/$name-vx-$i.results" | head -40 >"$out/$name-diff-$i.txt" || true
  fi
done
rm -rf "$work"
