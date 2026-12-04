#!/usr/bin/env bash
set -euo pipefail
version=${VXC_VERSION:-}
if [[ -z $version ]]; then
  ref=${VXC_ACTION_REF:-}
  [[ $ref =~ ^v[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z.-]+)?$ ]] || { echo "::error title=vxc::set the version input: the action ref '${ref}' is not a release tag such as v1.0.0" >&2; exit 2; }
  version=${ref#v}
fi
version=${version#v}
[[ $version =~ ^[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z.-]+)?$ ]] || { echo "::error title=vxc::version '${version}' is not X.Y.Z" >&2; exit 2; }
case ${RUNNER_OS:-$(uname -s)} in
  Linux) os=linux ;;
  macOS | Darwin) os=darwin ;;
  *) echo "::error title=vxc::no vxc release archive for ${RUNNER_OS:-$(uname -s)}; use go install vxc.versatile.sh/cmd/vxc@v${version}" >&2; exit 2 ;;
esac
case ${RUNNER_ARCH:-$(uname -m)} in
  X64 | x86_64 | amd64) arch=amd64 ;;
  ARM64 | aarch64 | arm64) arch=arm64 ;;
  *) echo "::error title=vxc::no vxc release archive for ${RUNNER_ARCH:-$(uname -m)}" >&2; exit 2 ;;
esac
base=${VXC_DOWNLOAD_BASE:-https://github.com/versatile-sh/vxc/releases/download}/v${version}
name=vxc_${version}_${os}_${arch}
work=${RUNNER_TEMP:?}/vxc-install
rm -rf "$work"
mkdir -p "$work/bin"
get() { curl -fsSL --retry 3 --proto '=https,file' -o "$work/$1" "$base/$1"; }
get "$name.tar.gz"
get SHA256SUMS
line=$(grep -E "^[0-9a-f]{64}  $name\.tar\.gz$" "$work/SHA256SUMS") || { echo "::error title=vxc::SHA256SUMS of v${version} lists no $name.tar.gz" >&2; exit 1; }
if command -v sha256sum >/dev/null; then
  (cd "$work" && sha256sum -c - <<<"$line" >/dev/null)
else
  (cd "$work" && shasum -a 256 -c - <<<"$line" >/dev/null)
fi || { echo "::error title=vxc::$name.tar.gz does not match its SHA256SUMS line" >&2; exit 1; }
tar -xzf "$work/$name.tar.gz" -C "$work"
for b in vxc vxc-typed; do
  [[ -x $work/$name/$b ]] || { echo "::error title=vxc::$name.tar.gz has no $b" >&2; exit 1; }
  install -m 0755 "$work/$name/$b" "$work/bin/$b"
done
echo "$work/bin" >>"${GITHUB_PATH:?}"
echo "version=$version" >>"${GITHUB_OUTPUT:?}"
echo "vxc $version ($os/$arch) installed"
