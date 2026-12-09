#!/usr/bin/env bash
set -euo pipefail

work=${RUNNER_TEMP:-$(mktemp -d)}/spawn-syscalls
rm -rf "$work"
mkdir -p "$work"
command -v strace >/dev/null || { sudo apt-get update -qq && sudo apt-get install -y -qq strace; }
git clone -q --depth 1 --branch v0.25.0 https://github.com/golang/mod "$work/x-mod"
export GOFLAGS=
cd "$work/x-mod/zip"
go test -c -o "$work/zip.test" .
calls=open,openat,openat2,stat,lstat,newfstatat,statx,access,faccessat,faccessat2,readlink,readlinkat,execve,execveat
{
  echo "### zip.test -test.short: traced syscalls, every process"
  echo '```'
  strace -f -c -e trace=$calls "$work/zip.test" -test.short 2>&1 >/dev/null | tail -25
  strace -f -qq -e trace=$calls -o "$work/all.log" "$work/zip.test" -test.short >/dev/null 2>&1 || true
  echo "traced calls: $(grep -cE '^[0-9]+ +[a-z]' "$work/all.log")"
  echo "openat O_WRONLY: $(grep -c 'O_WRONLY' "$work/all.log")"
  echo "openat O_RDWR: $(grep -c 'O_RDWR' "$work/all.log")"
  echo "calls naming the module dir: $(grep -c "$work/x-mod" "$work/all.log")"
  echo "processes: $(cut -d' ' -f1 "$work/all.log" | sort -u | wc -l)"
  echo "calls by the root process: $(grep -c "^$(head -1 "$work/all.log" | cut -d' ' -f1) " "$work/all.log")"
  grep -oE 'execve\("[^"]+"' "$work/all.log" | sort | uniq -c | sort -rn | head
  echo '```'
  for i in 1 2 3; do /usr/bin/time -f "zip.test wall %e s cpu %U+%S" "$work/zip.test" -test.short >/dev/null; done
} 2>&1 | tee -a "${GITHUB_STEP_SUMMARY:-/dev/null}"
