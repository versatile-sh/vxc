#!/usr/bin/env bash
# Builds the release archives the GitHub Action installs (vxc_<version>_<os>_<arch>.tar.gz, each with THIRD_PARTY_LICENSES),
# the SPDX and CycloneDX SBOMs (vxc_<version>_sbom.spdx.json, vxc_<version>_sbom.cdx.json) and SHA256SUMS from the pushed tags, and
# checks them with action/install.sh:
#   tools/release-archives.sh X.Y.Z <out dir>
# Each binary is built with `go install <module>@vX.Y.Z`, as users install it: a binary built from the tree reports "(devel)",
# and go install ignores go.work, so the archives hold what `go install` gives (upstream gofumpt, not tools/vendor's copy).
set -euo pipefail
v=${1:?usage: release-archives.sh X.Y.Z <out dir>}
out=${2:?usage: release-archives.sh X.Y.Z <out dir>}
[[ $v =~ ^[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z.-]+)?$ ]] || { echo "version must be X.Y.Z" >&2; exit 2; }
cd "$(git rev-parse --show-toplevel)"
mkdir -p "$out"
out=$(cd "$out" && pwd)
work=$(mktemp -d)
trap 'chmod -R u+w "$work" 2>/dev/null; rm -rf "$work"' EXIT
stamp=$(git log -1 --format=%ct "v$v")
base=github.com/versatile-sh/vxc
pkgs=("vxc.versatile.sh/cmd/vxc@v$v vxc.versatile.sh/cmd/vxc/vxc-typed@v$v" "$base/lint/cmd/vxlint@v$v" "$base/fmt/cmd/vxfmt@v$v" "$base/test/cmd/vxtest@v$v")
# GOENV=off: a GOBIN set with go env -w would make go install refuse to cross-compile
export GOENV=off GOWORK=off GOFLAGS=-trimpath CGO_ENABLED=0 GOBIN= GOPATH=$work/gopath GOMODCACHE=$work/modcache
export GOPROXY=https://proxy.golang.org,direct GOPRIVATE=github.com/versatile-sh,vxc.versatile.sh
host=$(go env GOHOSTOS)_$(go env GOHOSTARCH)
mkdir -p "$work/src" "$work/sbom"
git archive "v$v" | tar -x -C "$work/src"
cp tools/release/sbom/main.go "$work/sbom/main.go"
printf 'module sbom\n\ngo 1.27.3\n' >"$work/sbom/go.mod"
(cd "$work/sbom" && go build -o sbom .)
sbom=$work/sbom/sbom
goroot=$(cd "$work/src" && go env GOROOT)
for os in ${RELEASE_OS:-linux darwin}; do
  for arch in ${RELEASE_ARCH:-amd64 arm64}; do
    name=vxc_${v}_${os}_${arch}
    rm -rf "$GOPATH/bin"
    for p in "${pkgs[@]}"; do GOOS=$os GOARCH=$arch go install $p; done
    bin=$GOPATH/bin
    [[ ${os}_$arch == "$host" ]] || bin=$GOPATH/bin/${os}_$arch
    mkdir -p "$work/stage/$name"
    for b in vxc vxc-typed vxlint vxfmt vxtest; do install -m 0755 "$bin/$b" "$work/stage/$name/$b"; done
    git show "v$v:LICENSE" >"$work/stage/$name/LICENSE"
    git show "v$v:NOTICE" >"$work/stage/$name/NOTICE"
    git show "v$v:README.md" >"$work/stage/$name/README.md"
    git show "v$v:CHANGELOG.md" >"$work/stage/$name/CHANGELOG.md"
    "$sbom" licences -version "$v" -src "$work/src" -modcache "$GOMODCACHE" -stage "$work/stage" -platform "${os}_$arch" -goroot "$goroot" >"$work/stage/$name/THIRD_PARTY_LICENSES"
    tar -C "$work/stage" --sort=name --owner=0 --group=0 --numeric-owner --mtime="@$stamp" -cf - "$name" | gzip -n >"$out/$name.tar.gz"
    echo "built $name.tar.gz"
  done
done
"$sbom" documents -version "$v" -src "$work/src" -modcache "$GOMODCACHE" -stage "$work/stage" -dist "$out" -epoch "$stamp"
(cd "$out" && sha256sum vxc_"${v}"_*.tar.gz vxc_"${v}"_sbom.spdx.json vxc_"${v}"_sbom.cdx.json >SHA256SUMS)
# the action's installer, against these files, on this machine; the binaries must report the version
[[ -f $out/vxc_${v}_$host.tar.gz ]] || { echo "no archive for this machine ($host): action/install.sh not run" >&2; exit 0; }
gh=$work/gh && mkdir -p "$gh/v$v" && cp "$out"/* "$gh/v$v/"
RUNNER_TEMP=$work GITHUB_PATH=$work/path GITHUB_OUTPUT=$work/output GOLANGCI_LINT_VERSION= VXC_VERSION=$v VXC_DOWNLOAD_BASE=file://$gh action/install.sh
for b in vxc vxc-typed; do
  got=$("$work/vxc-install/bin/$b" -version 2>&1 | head -1)
  [[ $got == *"v$v"* ]] || { echo "$b -version printed '$got', not v$v" >&2; exit 1; }
  echo "$b: $got"
done
