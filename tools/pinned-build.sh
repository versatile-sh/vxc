#!/usr/bin/env bash
# pinned-build.sh   every module of go.work builds outside the workspace against the commit or tag of each vxc module its go.mod requires
# A module whose require lags behind the code that uses it fails here, as it fails in go install <module>@<commit>.
set -euo pipefail
cd "$(git rev-parse --show-toplevel)"
base=github.com/versatile-sh/vxc
mods=$(sed -n '/^use (/,/^)/p' go.work | grep -oE '\./[^ ]+' | sed 's#^\./##')
scratch=$(mktemp -d)
trap 'chmod -R u+w "$scratch"; rm -rf "$scratch"' EXIT
mkdir "$scratch/pin" "$scratch/tree"
for m in $mods; do echo "$base/$m $m"; done >"$scratch/dirs"

ref_of() {
  local dir=$1 version=$2
  if [[ $version =~ -([0-9a-f]{12})$ ]]; then git rev-parse --verify -q "${BASH_REMATCH[1]}^{commit}"; else git rev-parse --verify -q "refs/tags/$dir/$version^{commit}"; fi
}

pin() {
  local path=$1 version=$2 dir
  dir=$(awk -v p="$path" '$1 == p { print $2 }' "$scratch/dirs")
  [[ -n $dir && ! -e $scratch/pin/$dir ]] || return 0
  local ref
  ref=$(ref_of "$dir" "$version") || { echo "pinned-build: $path $version has no commit or tag in this clone" >&2; echo x >>"$scratch/unresolved"; return 1; }
  mkdir -p "$scratch/pin/$dir"
  git archive "$ref" -- "$dir" | tar -x -C "$scratch/pin" || { echo "pinned-build: cannot extract $path at $ref" >&2; echo x >>"$scratch/unresolved"; return 1; }
  echo "$path $dir" >>"$scratch/pinned"
  pins "$scratch/pin/$dir/go.mod"
}

pins() {
  local json
  json=$(go mod edit -json "$1") || { echo "pinned-build: cannot read $1" >&2; echo x >>"$scratch/unresolved"; return 1; }
  while read -r path version; do pin "$path" "$version" || true; done < <(jq -r '(.Require // [])[] | "\(.Path) \(.Version)"' <<<"$json")
}

fail=0
for m in $mods; do
  rm -rf "$scratch/pin" "$scratch/pinned"
  mkdir "$scratch/pin"
  : >"$scratch/pinned"
  rm -f "$scratch/unresolved"
  pins "$m/go.mod" || true
  [[ ! -s $scratch/unresolved ]] || { fail=1; continue; }
  rm -rf "$scratch/tree/$m"
  mkdir -p "$scratch/tree/$m"
  git ls-files -z --cached --others --exclude-standard -- "$m" | tar --null --ignore-failed-read -T - -cf - 2>/dev/null | tar -xf - -C "$scratch/tree"
  f=$scratch/tree/$m/go.mod
  while read -r path dir; do
    go mod edit -replace "$path=$scratch/pin/$dir" "$f"
  done <"$scratch/pinned"
  (cd "$scratch/tree/$m" && GOWORK=off GOFLAGS=-mod=mod GOSUMDB=off GOPRIVATE= go build ./...) || {
    echo "pinned-build: $m does not build against the vxc versions its go.mod requires (GOWORK=off go build ./...)" >&2
    fail=1
  }
done
exit $fail
