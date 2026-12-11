#!/bin/sh
set -eu

repo=versatile-sh/vxc

usage() {
  cat <<USAGE
Install vxc: the vxc, vxc-typed, vxlint, vxfmt and vxtest binaries, side by side.

Usage:
  curl -fsSL vxc.versatile.sh/install | sh
  curl -fsSL vxc.versatile.sh/install | sh -s -- [-b <dir>] [vX.Y.Z]

Options:
  -b <dir>   install into <dir> (default: \$VXC_INSTALL_DIR, else \$HOME/.local/bin)
  -h         print this help

Version: the argument, else \$VXC_VERSION, else the latest release.
Needs curl or wget, tar, and sha256sum or shasum. Never needs sudo.
Linux and macOS, amd64 and arm64. Elsewhere: go install vxc.versatile.sh/cmd/vxc@latest vxc.versatile.sh/cmd/vxc/vxc-typed@latest
USAGE
}

if [ -t 1 ] && [ -z "${NO_COLOR:-}" ]; then
  lime=$(printf '\033[38;5;190m') green=$(printf '\033[32m') red=$(printf '\033[31m') dim=$(printf '\033[2m') reset=$(printf '\033[0m')
else
  lime=''
  green=''
  red=''
  dim=''
  reset=''
fi

step() { printf '%s→%s %s\n' "$lime" "$reset" "$*"; }
ok() { printf '%s✓%s %s\n' "$green" "$reset" "$*"; }
die() {
  printf '%s✗%s %s\n' "$red" "$reset" "$*" >&2
  exit 1
}

dir=${VXC_INSTALL_DIR:-}
version=${VXC_VERSION:-}
while [ $# -gt 0 ]; do
  case $1 in
    -h | --help)
      usage
      exit 0
      ;;
    -b)
      [ $# -ge 2 ] || die "-b needs a directory"
      dir=$2
      shift 2
      ;;
    -b?*)
      dir=${1#-b}
      shift
      ;;
    -*) die "unknown option $1 (see -h)" ;;
    *)
      version=$1
      shift
      ;;
  esac
done
home=${HOME:?HOME is not set}
[ -n "$dir" ] || dir=$home/.local/bin

fallback="Supported: Linux and macOS on amd64 and arm64. Elsewhere use: go install vxc.versatile.sh/cmd/vxc@latest vxc.versatile.sh/cmd/vxc/vxc-typed@latest (needs Go 1.27.3 or later)"
os=$(printf '%s' "${VXC_INSTALL_UNAME_S:-$(uname -s)}" | tr '[:upper:]' '[:lower:]')
case $os in
  linux | darwin) ;;
  *) die "unsupported OS: $os. $fallback" ;;
esac
machine=${VXC_INSTALL_UNAME_M:-$(uname -m)}
case $machine in
  x86_64 | amd64) arch=amd64 ;;
  aarch64 | arm64) arch=arm64 ;;
  *) die "unsupported architecture: $machine. $fallback" ;;
esac

if command -v curl >/dev/null 2>&1; then
  fetch() { curl -sSfL -o "$2" "$1"; }
elif command -v wget >/dev/null 2>&1; then
  fetch() { wget -q -O "$2" "$1"; }
else
  die "curl or wget is required"
fi

if command -v sha256sum >/dev/null 2>&1; then
  sha256() { sha256sum "$1" | cut -d' ' -f1; }
elif command -v shasum >/dev/null 2>&1; then
  sha256() { shasum -a 256 "$1" | cut -d' ' -f1; }
else
  die "sha256sum or shasum is required to verify the download; refusing to install unverified binaries"
fi
command -v tar >/dev/null 2>&1 || die "tar is required"

base=${VXC_INSTALL_BASE_URL:-}
if [ -z "$version" ]; then
  [ -z "$base" ] || die "VXC_INSTALL_BASE_URL needs an explicit version"
  if command -v curl >/dev/null 2>&1; then
    final=$(curl -sSfL -o /dev/null -w '%{url_effective}' "https://github.com/$repo/releases/latest") || die "cannot resolve the latest release"
  else
    final=$(wget -q --server-response --spider --max-redirect=0 "https://github.com/$repo/releases/latest" 2>&1 | sed -n 's/^ *[Ll]ocation: *//p' | tr -d '\r' | head -n 1) || true
  fi
  version=${final##*/}
  [ -n "$version" ] || die "cannot resolve the latest release"
fi
version=v${version#v}
number=${version#v}
printf '%s\n' "$number" | grep -Eq '^[0-9]+\.[0-9]+\.[0-9]+$' || die "bad version $version (want vX.Y.Z)"

archive=vxc_${number}_${os}_${arch}.tar.gz
[ -n "$base" ] || base=https://github.com/$repo/releases/download/$version

tmp=$(mktemp -d "${TMPDIR:-/tmp}/vxc-install.XXXXXX") || die "cannot create a temporary directory"
staging=
cleanup() {
  rm -rf "$tmp"
  if [ -n "$staging" ]; then
    for n in vxc vxc-typed vxfmt vxlint vxtest; do rm -f "$dir/.$n.new"; done
  fi
}
trap cleanup EXIT
trap 'exit 1' HUP INT TERM

printf '%svxc%s %sinstaller%s\n' "$lime" "$reset" "$dim" "$reset"
step "downloading vxc $version ($os/$arch)"
fetch "$base/$archive" "$tmp/$archive" || die "download failed: $base/$archive"
fetch "$base/SHA256SUMS" "$tmp/SHA256SUMS" || die "download failed: $base/SHA256SUMS"

want=$(awk -v f="$archive" '$2 == f { print $1 }' "$tmp/SHA256SUMS")
[ -n "$want" ] || die "$archive is not listed in SHA256SUMS"
got=$(sha256 "$tmp/$archive")
[ "$got" = "$want" ] || die "checksum mismatch for $archive (want $want, got $got); refusing to install"
ok "checksum ok"

tar -xzf "$tmp/$archive" -C "$tmp" || die "cannot extract $archive"
src=$tmp/vxc_${number}_${os}_${arch}
[ -d "$src" ] || die "unexpected archive layout"

mkdir -p "$dir" 2>/dev/null || die "cannot create $dir; pick a directory you own with -b <dir>"
[ -w "$dir" ] || die "$dir is not writable; pick a directory you own with -b <dir> (no sudo needed)"

staging=1
names=
for name in vxc vxc-typed vxfmt vxlint vxtest; do
  f=$src/$name
  if [ ! -f "$f" ]; then
    case $name in vxc | vxc-typed) die "the archive has no $name" ;; esac
    continue
  fi
  if ! cp "$f" "$dir/.$name.new"; then
    die "cannot write $dir/.$name.new; nothing was installed"
  fi
  if ! chmod 755 "$dir/.$name.new"; then
    die "cannot make $dir/.$name.new executable; nothing was installed"
  fi
  if ! cmp -s "$f" "$dir/.$name.new"; then
    die "$dir/.$name.new differs from the archive (disk full?); nothing was installed"
  fi
  names=${names:+$names }$name
done

for name in $names; do
  if ! mv -f "$dir/.$name.new" "$dir/$name"; then
    die "cannot move $name into $dir; the install may be partial, run the installer again"
  fi
done
staging=
names=$(printf '%s' "$names" | sed 's/ /, /g')

shown=$dir
case $dir in "$home"/*) shown="~${dir#"$home"}" ;; esac
ok "installed $names to $shown"

if [ -x "$dir/vxlint" ]; then
  if check=$("$dir/vxlint" --version 2>&1); then
    ok "$check"
  else
    die "the files were installed to $shown, but $dir/vxlint --version failed: $check"
  fi
fi

case ":$PATH:" in
  *":$dir:"*) ;;
  *)
    line="export PATH=\"$dir:\$PATH\""
    quote="'"
    printf '%s!%s %s is not on your PATH. Add it for your shell:\n' "$lime" "$reset" "$shown"
    case ${SHELL:-} in
      */fish) printf '    fish_add_path "%s"\n' "$dir" ;;
      */zsh) printf '    echo %s%s%s >> ~/.zshrc && %s\n' "$quote" "$line" "$quote" "$line" ;;
      *) printf '    echo %s%s%s >> ~/.bashrc && %s\n' "$quote" "$line" "$quote" "$line" ;;
    esac
    ;;
esac
printf '%snext:%s cd your-module && vxlint ./...\n' "$dim" "$reset"
