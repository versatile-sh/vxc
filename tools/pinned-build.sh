#!/usr/bin/env bash
# pinned-build.sh   every module of go.work builds outside the workspace against the commit or tag of each vxc module its go.mod requires
# A module whose require lags behind the code that uses it fails here, as it fails in go install <module>@<commit>.
# Every command is checked by hand: a function called on the left of || runs with set -e off, so a failure that is not recorded is lost.
set -uo pipefail
cd "$(git rev-parse --show-toplevel)" || exit 2
base=github.com/versatile-sh/vxc
mods=$(sed -n '/^use (/,/^)/p' go.work | grep -oE '\./[^ ]+' | sed 's#^\./##') || exit 2
scratch=$(mktemp -d) || exit 2
trap 'chmod -R u+w "$scratch"; rm -rf "$scratch"' EXIT
mkdir "$scratch/pin" "$scratch/tree" || exit 2
for m in $mods; do echo "$base/$m $m"; done >"$scratch/dirs" || exit 2

bad() {
  echo "pinned-build: $*" >&2
  echo x >>"$scratch/bad"
}

ref_of() {
  local dir=$1 version=$2
  if [[ $version =~ -([0-9a-f]{12})$ ]]; then git rev-parse --verify -q "${BASH_REMATCH[1]}^{commit}"; else git rev-parse --verify -q "refs/tags/$dir/$version^{commit}"; fi
}

pin() {
  local path=$1 version=$2 dir ref
  dir=$(awk -v p="$path" '$1 == p { print $2 }' "$scratch/dirs") || { bad "awk failed for $path"; return 1; }
  [[ -n $dir && ! -e $scratch/pin/$dir ]] || return 0
  ref=$(ref_of "$dir" "$version") || { bad "$path $version has no commit or tag in this clone"; return 1; }
  mkdir -p "$scratch/pin/$dir" || { bad "cannot create the copy of $path"; return 1; }
  git archive "$ref" -- "$dir" | tar -x -C "$scratch/pin" || { bad "cannot extract $path at $ref"; return 1; }
  echo "$path $dir" >>"$scratch/pinned" || { bad "cannot record $path"; return 1; }
  pins "$scratch/pin/$dir/go.mod" || return 1
}

pins() {
  local json list path version
  json=$(go mod edit -json "$1") || { bad "go mod edit -json $1 failed"; return 1; }
  list=$(jq -r '(.Require // [])[] | "\(.Path) \(.Version)"' <<<"$json") || { bad "jq failed on $1"; return 1; }
  while read -r path version; do
    [[ -n $path ]] || continue
    pin "$path" "$version" || return 1
  done <<<"$list"
}

check() {
  local m=$1 f path dir
  rm -rf "$scratch/pin" "$scratch/pinned" "$scratch/tree/$m" "$scratch/bad" || return 1
  mkdir "$scratch/pin" || return 1
  : >"$scratch/pinned" || return 1
  pins "$m/go.mod" || return 1
  [[ ! -s $scratch/bad ]] || return 1
  mkdir -p "$scratch/tree/$m" || return 1
  git ls-files -z --cached --others --exclude-standard -- "$m" | tar --null --ignore-failed-read -T - -cf - 2>/dev/null | tar -xf - -C "$scratch/tree" || { bad "cannot copy $m"; return 1; }
  f=$scratch/tree/$m/go.mod
  while read -r path dir; do
    go mod edit -replace "$path=$scratch/pin/$dir" "$f" || { bad "go mod edit -replace $path failed"; return 1; }
  done <"$scratch/pinned"
  (cd "$scratch/tree/$m" && GOWORK=off GOFLAGS=-mod=mod GOSUMDB=off GOPRIVATE= go build ./...) || {
    bad "$m does not build against the vxc versions its go.mod requires (GOWORK=off go build ./...)"
    return 1
  }
}

fail=0
for m in $mods; do
  check "$m" || fail=1
done
exit $fail
