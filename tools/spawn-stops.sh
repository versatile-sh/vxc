#!/usr/bin/env bash
set -euo pipefail

work=${RUNNER_TEMP:-$(mktemp -d)}/spawn-stops
rm -rf "$work"
mkdir -p "$work"
command -v strace >/dev/null || { sudo apt-get update -qq && sudo apt-get install -y -qq strace; } >/dev/null
here=$(cd "$(dirname "$0")" && pwd)
git clone -q --depth 1 --branch v0.25.0 https://github.com/golang/mod "$work/x-mod"
git clone -q --depth 1 --branch v0.7.0 https://github.com/google/go-cmp "$work/go-cmp"
export GOFLAGS=
calls=open,openat,openat2,stat,lstat,newfstatat,statx,access,faccessat,faccessat2,readlink,readlinkat,execve,execveat
goroot=$(go env GOROOT)
{
  for pkg in x-mod/zip x-mod/modfile go-cmp/cmp; do
    dir="$work/$pkg"
    root="${pkg%%/*}"
    (cd "$dir" && go test -c -o "$work/t.test" .)
    (cd "$dir" && strace -f -qq -s 256 -e signal=none -e trace=$calls -o "$work/s.log" "$work/t.test" -test.short >/dev/null 2>&1 || true)
    echo "### observed calls of $pkg tests, by class"
    echo
    python3 "$here/spawn-stops.py" "$work/s.log" "$work/$root" "$goroot"
    echo
  done
} | tee -a "${GITHUB_STEP_SUMMARY:-/dev/null}"
