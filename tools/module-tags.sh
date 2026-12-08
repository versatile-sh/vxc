#!/usr/bin/env bash
# module-tags.sh                  every version of an in-repo module that another in-repo go.mod requires has its tag
# module-tags.sh --remote origin  the same against the tags of a remote, the ones `go install <module>@<commit>` sees
# The tag of the module in <dir> at vX.Y.Z is <dir>/vX.Y.Z. Pseudo-versions and requires the same go.mod replaces
# with a local path need no tag. One line per missing tag; exit 1 when one is missing.
set -euo pipefail
cd "$(git rev-parse --show-toplevel)"
remote=""
if [[ ${1:-} == --remote ]]; then remote=${2:?usage: module-tags.sh [--remote <name>]}; fi
scratch=$(mktemp -d)
trap 'rm -rf "$scratch"' EXIT

git ls-files -- '*go.mod' ':!:**/testdata/**' ':!:tools/vendor/**' >"$scratch/gomods"
while read -r f; do
  printf '%s %s\n' "$(sed -n 's/^module[[:space:]]*//p' "$f" | tr -d '"\r')" "$(dirname "$f")"
done <"$scratch/gomods" >"$scratch/modules"

if [[ -n $remote ]]; then
  git ls-remote --tags "$remote" | sed -n 's#.*refs/tags/##p' | sed 's/\^{}$//'
else
  git tag -l
fi | LC_ALL=C sort -u >"$scratch/tags"

missing=0
while read -r f; do
  go mod edit -json "$f" >"$scratch/json"
  jq -r '(.Replace // []) | map(select(.New.Path | test("^[./]"))) | .[].Old.Path' "$scratch/json" >"$scratch/local"
  jq -r '(.Require // [])[] | "\(.Path) \(.Version)"' "$scratch/json" | while read -r path version; do
    dir=$(awk -v p="$path" '$1 == p { print $2 }' "$scratch/modules")
    [[ -n $dir ]] || continue
    grep -qxF "$path" "$scratch/local" && continue
    [[ $version =~ ^v[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z.-]+)?$ && ! $version =~ [-.][0-9]{14}-[0-9a-f]{12}$ ]] || continue
    if [[ $dir == . ]]; then tag=$version; else tag=$dir/$version; fi
    grep -qxF "$tag" "$scratch/tags" && continue
    echo "module-tags: $f requires $path $version: no tag $tag${remote:+ on $remote}"
    echo x >>"$scratch/missing"
  done
done <"$scratch/gomods"
[[ ! -s $scratch/missing ]] || missing=1
exit $missing
