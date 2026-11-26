#!/usr/bin/env bash
set -euo pipefail
version=v0.12.0
here=$(cd "$(dirname "$0")" && pwd)
dest=$here/vendor/mvdan.cc/gofumpt
src=$(go env GOMODCACHE)/mvdan.cc/gofumpt@$version
[ -d "$src" ] || go mod download mvdan.cc/gofumpt@$version
rm -rf "$dest"
mkdir -p "$dest"
(cd "$src" && find . -type f \( -name '*.go' ! -name '*_test.go' -o -name go.mod -o -name go.sum -o -name 'LICENSE*' \) \
  ! -path '*/testdata/*' -print0 | xargs -0 -I{} install -D -m 0644 {} "$dest/{}")
for p in "$here"/gofumpt-*.patch; do
  [ -e "$p" ] || continue
  patch -s -d "$dest" -p1 < "$p"
done
echo "vendored mvdan.cc/gofumpt $version with the gofumpt-*.patch files into $dest"
