#!/usr/bin/env bash
# One-command release of the vxc Go modules (kit, lint, bench, test), the repository tag and the GitHub release.
#
#   mise run release -- prepare 0.3.0   in the release PR, last, after rebasing: pin the modules to the version and write their go.sum lines
#   mise run release -- publish 0.3.0   on an up-to-date main after the PR merged: check, tag, push, GitHub release, resolve
#
# The release PR also moves CHANGELOG.md [Unreleased] to "## [0.3.0] - <date>" (with its compare links).
# `go install .../lint/cmd/vxlint@v0.3.0` ignores replace directives and go.work, so lint, bench and test must require the tagged
# versions of the modules they use, and their go.sum must hold the hashes the tags will have: `prepare` computes them from the tree.
set -euo pipefail
cd "$(git rev-parse --show-toplevel)"
cmd=${1:?usage: release.sh prepare|publish X.Y.Z}
v=${2:?usage: release.sh prepare|publish X.Y.Z}
[[ $v =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]] || { echo "version must be X.Y.Z" >&2; exit 2; }
base=github.com/versatile-sh/vxc

# lines <module> prints the go.sum lines the tag of <dir> will have
lines() {
  local t; t=$(mktemp -d)
  cp tools/release/gosum.go "$t/main.go"
  printf 'module gosum\n\ngo 1.27.3\n\nrequire golang.org/x/mod v0.43.0\n' > "$t/go.mod"
  (cd "$t" && GOWORK=off GOFLAGS=-mod=mod go build -o gosum . ) && "$t/gosum" "$base/$1" "v$v" "$PWD/$1"
  rm -rf "$t"
}


case $cmd in
prepare)
  sed -i -E "s#^(\t$base/(kit|lint)) v[0-9][^ ]*#\1 v$v#" lint/go.mod bench/go.mod test/go.mod tools/vxparser/go.mod
  # go.work keeps local development on the working tree: the workspace cannot override a version it has no tag for
  sed -i -E "s#^(\t$base/(kit|lint)) v[0-9][^ ]* =>#\1 v$v =>#" go.work
  ! grep -n '^replace' lint/go.mod bench/go.mod test/go.mod || { echo "replace directives break go install; remove them" >&2; exit 1; }
  for f in lint/go.sum bench/go.sum test/go.sum; do sed -i "\#^$base/\(kit\|lint\) v[0-9.]* #d;\#^$base/\(kit\|lint\) v[0-9.]*/go.mod #d" "$f"; done
  lines kit | tee -a lint/go.sum test/go.sum >> bench/go.sum
  # lint's hash covers its go.mod and go.sum, so it is computed after they are final
  lines lint >> bench/go.sum
  for f in lint/go.sum bench/go.sum test/go.sum; do LC_ALL=C sort -o "$f" "$f"; done
  git diff --stat
  ;;
publish)
  [[ $(git branch --show-current) == main ]] || { echo "not on main" >&2; exit 1; }
  git fetch -q origin main --tags
  [[ -z $(git status --porcelain) && $(git rev-parse HEAD) == $(git rev-parse origin/main) ]] || { echo "main is dirty or not equal to origin/main" >&2; exit 1; }
  grep -q "^## \[$v\] - " CHANGELOG.md || { echo "CHANGELOG.md has no [$v] section" >&2; exit 1; }
  grep -q "^\[$v\]: " CHANGELOG.md || { echo "CHANGELOG.md has no [$v] compare link" >&2; exit 1; }
  for m in lint bench test; do
    grep -qE "^\s$base/(kit|lint) v$v$" $m/go.mod || { echo "$m/go.mod does not require the modules at v$v: run prepare" >&2; exit 1; }
  done
  if ! { lines kit; lines lint; } | while read -r l; do grep -qxF "$l" bench/go.sum; done; then echo "go.sum hashes are stale: run prepare" >&2; exit 1; fi
  ! git rev-parse -q --verify "refs/tags/v$v" >/dev/null || { echo "tag v$v exists" >&2; exit 1; }
  notes=$(mktemp)
  awk -v h="## [$v] - " 'index($0,h)==1{p=1;next} p&&/^## \[/{exit} p&&/^\[[^]]+\]: /{exit} p' CHANGELOG.md | sed -e :a -e '/^\n*$/{$d;N;ba' -e '}' > "$notes"
  git tag -a "v$v" -m "vxc v$v"
  for m in kit lint bench test; do git tag -a "$m/v$v" -m "vxc $m v$v"; done
  git push origin "v$v" "kit/v$v" "lint/v$v" "bench/v$v" "test/v$v"
  gh release create "v$v" --verify-tag --title "vxc v$v" --notes-file "$notes"
  for m in kit lint bench test; do GOPROXY=direct GOPRIVATE=github.com/versatile-sh go list -m "$base/$m@v$v"; done
  ;;
*) echo "usage: release.sh prepare|publish X.Y.Z" >&2; exit 2 ;;
esac
