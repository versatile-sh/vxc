#!/usr/bin/env bash
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd)
dest=$here/../lint/host/internal/upstream
to=github.com/versatile-sh/vxc/lint/host/internal/upstream
modules=(
  "github.com/ccojocar/zxcvbn-go v1.0.4 ccojocar/zxcvbn-go . adjacency data entropy frequency match matching scoring utils/math"
  "github.com/ckaznocha/intrange v0.3.1 ckaznocha/intrange ."
  "github.com/gostaticanalysis/analysisutil v0.7.1 gostaticanalysis/analysisutil ."
  "github.com/gostaticanalysis/comment v1.5.0 gostaticanalysis/comment . passes/commentmap"
  "github.com/gostaticanalysis/nilerr v0.1.2 gostaticanalysis/nilerr ."
  "github.com/kkHAIKE/contextcheck v1.1.6 kkHAIKE/contextcheck ."
  "github.com/moricho/tparallel v0.3.2 moricho/tparallel . pkg/ssafunc pkg/ssainstr"
  "github.com/ryanrolds/sqlclosecheck v0.6.0 ryanrolds/sqlclosecheck pkg/analyzer"
  "github.com/securego/gosec/v2 v2.29.0 securego/gosec . analyzers cwe internal/ssautil issue rules taint"
  "github.com/sivchari/containedctx v1.0.3 sivchari/containedctx ."
  "github.com/sonatard/noctx v0.5.1 sonatard/noctx ."
  "github.com/timakin/bodyclose v0.0.0-20260723120731-857993a2939c timakin/bodyclose passes/bodyclose"
)
rewrite=()
for m in "${modules[@]}"; do
  read -r module _ dir _ <<< "$m"
  rewrite+=("$module=$to/$dir")
done
for m in "${modules[@]}"; do
  read -r module version dir pkgs <<< "$m"
  "$here/vendor-module.sh" tools/vendor-analyzers.sh "$module" "$version" "$dest/$dir" "$pkgs" "${rewrite[@]}"
done
patch -s -d "$dest/ccojocar/zxcvbn-go" -p1 < "$here/zxcvbn-lazy-init.patch"
echo "patched ccojocar/zxcvbn-go with zxcvbn-lazy-init.patch"
patch -s -d "$dest/timakin/bodyclose" -p1 < "$here/bodyclose-settings.patch"
echo "patched timakin/bodyclose with bodyclose-settings.patch"
patch -s -d "$dest/securego/gosec" -p1 < "$here/gosec-lazy-secret-patterns.patch"
echo "patched securego/gosec with gosec-lazy-secret-patterns.patch"
