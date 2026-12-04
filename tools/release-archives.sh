#!/usr/bin/env bash
# Builds the release archives the GitHub Action installs (vxc_<version>_<os>_<arch>.tar.gz and SHA256SUMS):
#   tools/release-archives.sh X.Y.Z <out dir>
set -euo pipefail
v=${1:?usage: release-archives.sh X.Y.Z <out dir>}
out=${2:?usage: release-archives.sh X.Y.Z <out dir>}
[[ $v =~ ^[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z.-]+)?$ ]] || { echo "version must be X.Y.Z" >&2; exit 2; }
cd "$(git rev-parse --show-toplevel)"
mkdir -p "$out"
out=$(cd "$out" && pwd)
stage=$(mktemp -d)
trap 'rm -rf "$stage"' EXIT
stamp=$(git log -1 --format=%ct)
for os in ${RELEASE_OS:-linux darwin}; do
  for arch in ${RELEASE_ARCH:-amd64 arm64}; do
    name=vxc_${v}_${os}_${arch}
    mkdir -p "$stage/$name"
    CGO_ENABLED=0 GOOS=$os GOARCH=$arch go build -trimpath -o "$stage/$name/" ./cmd/vxc ./cmd/vxc/vxc-typed ./lint/cmd/vxlint ./fmt/cmd/vxfmt ./test/cmd/vxtest
    cp LICENSE NOTICE README.md CHANGELOG.md "$stage/$name/"
    tar -C "$stage" --sort=name --owner=0 --group=0 --numeric-owner --mtime="@$stamp" -cf - "$name" | gzip -n >"$out/$name.tar.gz"
    echo "built $name.tar.gz"
  done
done
(cd "$out" && sha256sum vxc_"${v}"_*.tar.gz >SHA256SUMS)
