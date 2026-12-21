#!/usr/bin/env bash
# One-command release of every Go module listed in go.work, the repository tag and the GitHub release.
#
#   mise run release -- prepare 0.3.0   in the release PR, last, after rebasing: pin the modules to the version and write their go.sum lines
#   mise run release -- publish 0.3.0   on an up-to-date main after the PR merged: check, tag, push, draft GitHub release, resolve,
#                                       go install, then the release workflow (.github/workflows/release.yml) builds the archives,
#                                       SBOMs and SHA256SUMS on a GitHub-hosted runner, attests and uploads them; the archives are
#                                       verified with gh attestation verify, then the release is made public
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
  # a module replaced at a tag and at a pseudo-version is now listed twice at the same version, which go.work refuses
  awk -v b="$base/" 'index($0, b) && / => / && seen[$0]++ {next} {print}' bench/go.work > "$gosum/bench.work" && cat "$gosum/bench.work" > bench/go.work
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
  # CI must have passed on the commit being tagged: publish does not rerun it
  ci=$(gh run list --commit "$(git rev-parse HEAD)" --workflow ci.yml --event push --json conclusion --jq '.[0].conclusion // ""')
  [[ $ci == success ]] || { echo "ci.yml on $(git rev-parse --short HEAD) is '${ci:-not run}', not success" >&2; exit 1; }
  # The 10x floor is a target, not a release gate: print its counts as CI does (mise run bench:verdict fails on them).
  mise exec -- node docs/benchmarks/src/verdicts.mjs --floor --report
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
  tools/pinned-build.sh || { git tag -d $tags >/dev/null; echo "a module does not build against the tagged versions it requires: nothing was pushed" >&2; exit 1; }
  git push origin $tags
  # a draft until its archives are uploaded: the action downloads them as soon as the release is public
  gh release create "v$v" --verify-tag --draft --title "vxc v$v" --notes-file "$notes"
  trap 'echo "publish stopped after the tags were pushed: v$v is a draft release. Resume with: gh workflow run release.yml --ref v$v -f version=$v, wait for it, check the assets with gh attestation verify, then gh release edit v$v --draft=false" >&2' ERR
  export GOPROXY=direct GOPRIVATE=github.com/versatile-sh GOWORK=off
  for m in $mods; do [[ $m == cmd/vxc ]] || go list -m "$(path "$m")@v$v"; done
  out=$(mktemp -d)
  for c in $(find */cmd -name main.go -not -path '*/testdata/*' -printf '%h\n' | grep -E "^($alt)/" | sort); do GOBIN=$out/${c//\//_} go install "$base/$c@v$v"; echo "installed $c"; done
  GOBIN=$out/vxc GOPRIVATE=github.com/versatile-sh,vxc.versatile.sh go install "$(path cmd/vxc)@v$v" "$(path cmd/vxc)/vxc-typed@v$v" ||
    { echo "vxc.versatile.sh/cmd/vxc@v$v does not resolve: the site must answer ?go-get=1 publicly; the tags are pushed and the release is a draft" >&2; exit 1; }
  echo "installed cmd/vxc and cmd/vxc/vxc-typed"
  # the binaries users install must report the release; the bench and porting tools have no -version
  for b in "$out"/vxc/vxc "$out"/vxc/vxc-typed "$out"/lint_cmd_vxlint/vxlint "$out"/fmt_cmd_vxfmt/vxfmt "$out"/test_cmd_vxtest/vxtest; do
    got=$("$b" -version 2>&1 | head -1)
    [[ $got == *" v$v" ]] || { echo "$b -version printed '$got', not v$v" >&2; exit 1; }
    echo "$got"
  done
  tools/module-sums.sh served "$v"
  since=$(date -u +%Y-%m-%dT%H:%M:%SZ)
  gh workflow run release.yml --ref "v$v" -f version="$v"
  run=
  for _ in $(seq 60); do
    run=$(gh run list --workflow release.yml --event workflow_dispatch --branch "v$v" --json databaseId,createdAt --jq "[.[] | select(.createdAt >= \"$since\")][0].databaseId // empty")
    [[ -z $run ]] || break
    sleep 5
  done
  [[ -n $run ]] || { echo "the release workflow did not start for v$v" >&2; exit 1; }
  gh run watch "$run" --exit-status
  check=$(mktemp -d)
  gh release download "v$v" --dir "$check" --pattern SHA256SUMS --pattern "vxc_${v}_*.tar.gz" --pattern "vxc_${v}_sbom.*.json"
  (cd "$check" && sha256sum -c SHA256SUMS)
  for f in "$check"/vxc_"${v}"_*.tar.gz "$check"/SHA256SUMS; do gh attestation verify "$f" -R versatile-sh/vxc >/dev/null; echo "attested $(basename "$f")"; done
  gh release edit "v$v" --draft=false
  echo "released v$v: https://github.com/versatile-sh/vxc/releases/tag/v$v"
  ;;
*) echo "usage: release.sh prepare|publish X.Y.Z" >&2; exit 2 ;;
esac
