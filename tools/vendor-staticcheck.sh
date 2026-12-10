#!/usr/bin/env bash
set -euo pipefail
version=v0.8.2
here=$(cd "$(dirname "$0")" && pwd)
dest=$here/staticcheck
module=github.com/versatile-sh/vxc/tools/staticcheck
src=$(go env GOMODCACHE)/honnef.co/go/tools@$version
[ -d "$src" ] || go mod download honnef.co/go/tools@$version
rm -rf "$dest"
mkdir -p "$dest"
(cd "$src" && find . -type f \( -name '*.go' ! -name '*_test.go' -o -name go.mod -o -name go.sum -o -name 'LICENSE*' \) \
  ! -path '*/testdata/*' ! -path './cmd/*' ! -path './_benchmarks/*' -print0 | xargs -0 -I{} install -D -m 0644 {} "$dest/{}")
patch -s -d "$dest" -p1 < "$here/staticcheck-init-docs.patch"
patch -s -d "$dest" -p1 < "$here/staticcheck-unused-encoder.patch"
patch -s -d "$dest" -p1 < "$here/staticcheck-pattern-fastpath.patch"
patch -s -d "$dest" -p1 < "$here/staticcheck-facts-on-demand.patch"
for p in typeutil-single-term ir-compact-graph ir-lazy-imports ir-skip-bodies ir-clear-debugref-tail ir-debugref-bulk-remove ir-exprtovalue-sorted ir-alloc-store-referrers ir-liftable-trivial ir-lift-lazy-map callcheck-name-prefilter; do
  patch -s --no-backup-if-mismatch -d "$dest" -p1 < "$here/staticcheck-$p.patch"
done
grep -rlI "honnef[.]co/go/tools" "$dest" --include="*.go" --include=go.mod | xargs sed -i "s#honnef[.]co/go/tools#$module#g"
echo "vendored honnef.co/go/tools $version with the staticcheck-*.patch files into $dest as module $module"
