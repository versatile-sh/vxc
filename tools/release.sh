#!/usr/bin/env bash
# One-command release of every Go module listed in go.work, the repository tag and the GitHub release.
#
#   mise run release -- prepare 0.3.0   in the release PR, last, after rebasing: pin the modules to the version and write their go.sum lines
#   mise run release -- publish 0.3.0   on an up-to-date main after the PR merged: check, tag, push, GitHub release, resolve, go install
#
# The release PR also moves CHANGELOG.md [Unreleased] to "## [0.3.0] - <date>" (with its compare links).
# `go install .../lint/cmd/vxlint@v0.3.0` ignores replace directives and go.work, so every module must require the tagged
# versions of the vxc modules it uses without a replace, and its go.sum must hold the hashes the tags will have: `prepare` computes
# them from the tree. go.work keeps local development on the working tree through versioned replaces. Modules outside go.work
# (tools/*) are only pinned, their replace directives stay.
set -euo pipefail
cd "$(git rev-parse --show-toplevel)"
cmd=${1:?usage: release.sh prepare|publish X.Y.Z}
v=${2:?usage: release.sh prepare|publish X.Y.Z}
[[ $v =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]] || { echo "version must be X.Y.Z" >&2; exit 2; }
base=github.com/versatile-sh/vxc
# every module of the workspace and bench (its own bench/go.work), by directory
mods=$(tools/modules.sh | cut -d' ' -f2)
alt=$(echo $mods | tr ' ' '|')
path() { [[ $1 == cmd/vxc ]] && echo "vxc.versatile.sh/cmd/vxc" || echo "$base/$1"; }

gosum=$(mktemp -d)
trap 'rm -rf "$gosum"' EXIT
cp tools/release/gosum.go "$gosum/main.go"
printf 'module gosum\n\ngo 1.27.3\n\nrequire golang.org/x/mod v0.43.0\n' > "$gosum/go.mod"
(cd "$gosum" && GOWORK=off GOFLAGS=-mod=mod go build -o gosum .)

case $cmd in
prepare)
  # pin the requires and drop the replaces of the vxc modules (a pseudo-version is pinned too)
  for f in $(for m in $mods; do echo "$m/go.mod"; done) $(find tools -name go.mod); do
    sed -i -E "s#^(\t|require )($base/($alt)) v[0-9][^ ]*#\1\2 v$v#" "$f"
    [[ $f == tools/* ]] || {
      sed -i -E "\#^replace $base/#d;\#^\t$base/[a-z]+ (v[^ ]+ )?=>#d" "$f"
      perl -0pi -e 's/\nreplace \(\s*\)\n/\n/g' "$f"
    }
  done
  # go.work keeps local development on the working tree: the workspace cannot override a version it has no tag for
  others=$(perl -0ne 'print $1 if /\nreplace \((.*?)\n\)\n/s' go.work | grep -vF "$base/" | grep . || true)
  perl -0pi -e 's/\nreplace \(.*?\n\)\n//s' go.work
  { printf '\nreplace (\n'; for m in $mods; do [[ $m == cmd/* || $m == bench ]] || printf '\t%s/%s v%s => ./%s\n' "$base" "$m" "$v" "$m"; done; [[ -z $others ]] || printf '%s\n' "$others"; printf ')\n'; } >> go.work
  sed -i -E "s#^(\t$base/($alt)) v[0-9][^ ]* =>#\1 v$v =>#" bench/go.work
  # go mod tidy against a file proxy of the tree is what a consumer's go command does, so go.sum gets the lines it needs in its order;
  # a module's hash covers its go.mod and go.sum, so repeat until nothing moves
  px=$(mktemp -d)
  cache=$(mktemp -d)
  trap 'chmod -R u+w "$px" "$cache" 2>/dev/null; rm -rf "$gosum" "$px" "$cache"' EXIT
  for _ in $mods x; do
    rm -rf "$px"/*
    "$gosum/gosum" proxy "$px" "v$v" "$PWD" $mods
    chmod -R u+w "$cache" && rm -rf "$cache/github.com/versatile-sh" "$cache/vxc.versatile.sh" "$cache/cache/download/github.com/versatile-sh" "$cache/cache/download/vxc.versatile.sh"
    for m in $mods; do
      touch "$m/go.sum"
      sed -i -E "\#^($base/|vxc\\.versatile\\.sh/)#d" "$m/go.sum"
      (cd "$m" && GOWORK=off GOFLAGS=-mod=mod GOMODCACHE=$cache GOPROXY=file://$px,https://proxy.golang.org GOSUMDB=off GOPRIVATE=github.com/versatile-sh/bench-engine go mod tidy)
      [[ -s $m/go.sum ]] || rm "$m/go.sum"
    done
    sums=$( (cat $(for m in $mods; do echo "$m/go.mod $m/go.sum"; done) 2>/dev/null || true) | md5sum)
    [[ ${last:-} != "$sums" ]] || break
    last=$sums
  done
  git diff --stat
  ;;
publish)
  [[ $(git branch --show-current) == main ]] || { echo "not on main" >&2; exit 1; }
  git fetch -q origin main --tags
  [[ -z $(git status --porcelain) && $(git rev-parse HEAD) == $(git rev-parse origin/main) ]] || { echo "main is dirty or not equal to origin/main" >&2; exit 1; }
  grep -q "^## \[$v\] - " CHANGELOG.md || { echo "CHANGELOG.md has no [$v] section" >&2; exit 1; }
  grep -q "^\[$v\]: " CHANGELOG.md || { echo "CHANGELOG.md has no [$v] compare link" >&2; exit 1; }
  mise run bench:verdict || { echo "the 10x floor is red: every peer, corpus, scenario and metric must be at least 10x and measured" >&2; exit 1; }
  # prepare must be a no-op: pins, replaces and hashes already match the tree
  tools/release.sh prepare "$v" >/dev/null
  [[ -z $(git status --porcelain) ]] || { echo "prepare changes the tree; it was not run in the release PR:"; git status --short; git checkout -q -- .; exit 1; }
  tools/standalone-build.sh || { echo "a module does not build outside the workspace: nothing was tagged" >&2; exit 1; }
  ! git rev-parse -q --verify "refs/tags/v$v" >/dev/null || { echo "tag v$v exists" >&2; exit 1; }
  notes=$(mktemp)
  awk -v h="## [$v] - " 'index($0,h)==1{p=1;next} p&&/^## \[/{exit} p&&/^\[[^]]+\]: /{exit} p' CHANGELOG.md | sed -e :a -e '/^\n*$/{$d;N;ba' -e '}' > "$notes"
  git tag -a "v$v" -m "vxc v$v"
  tags="v$v"
  for m in $mods; do git tag -a "$m/v$v" -m "vxc $m v$v"; tags+=" $m/v$v"; done
  tools/module-tags.sh || { git tag -d $tags >/dev/null; echo "a go.mod requires an in-repo module version with no tag: nothing was pushed" >&2; exit 1; }
  git push origin $tags
  gh release create "v$v" --verify-tag --title "vxc v$v" --notes-file "$notes"
  export GOPROXY=direct GOPRIVATE=github.com/versatile-sh GOWORK=off
  for m in $mods; do [[ $m == cmd/vxc ]] || go list -m "$(path "$m")@v$v"; done
  out=$(mktemp -d)
  for c in $(find */cmd -name main.go -not -path '*/testdata/*' -printf '%h\n' | grep -E "^($alt)/" | sort); do GOBIN=$out/${c//\//_} go install "$base/$c@v$v"; echo "installed $c"; done
  GOBIN=$out/vxc GOPRIVATE=github.com/versatile-sh,vxc.versatile.sh go install "$(path cmd/vxc)@v$v" "$(path cmd/vxc)/vxc-typed@v$v" && echo "installed cmd/vxc and cmd/vxc/vxc-typed" ||
    echo "vxc.versatile.sh/cmd/vxc@v$v does not resolve yet: the site must answer ?go-get=1 publicly and the repository must be public" >&2
  for b in "$out"/*/*; do "$b" -version; done
  tools/module-sums.sh served "$v"
  ;;
*) echo "usage: release.sh prepare|publish X.Y.Z" >&2; exit 2 ;;
esac
