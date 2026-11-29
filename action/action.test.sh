#!/usr/bin/env bash
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd)
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
fail() { echo "FAIL: $*" >&2; exit 1; }
v=9.9.9
mkdir -p "$tmp/stage/vxc_${v}_linux_amd64" "$tmp/rel/v$v" "$tmp/fake"
for b in vxc vxc-typed; do
  printf '#!/bin/sh\necho %s "$@"\n' "$b" >"$tmp/stage/vxc_${v}_linux_amd64/$b"
  chmod +x "$tmp/stage/vxc_${v}_linux_amd64/$b"
done
tar -C "$tmp/stage" -czf "$tmp/rel/v$v/vxc_${v}_linux_amd64.tar.gz" "vxc_${v}_linux_amd64"
(cd "$tmp/rel/v$v" && sha256sum "vxc_${v}_linux_amd64.tar.gz" >SHA256SUMS)

install_with() {
  rm -rf "$tmp/runner" && mkdir -p "$tmp/runner"
  : >"$tmp/runner/path"
  : >"$tmp/runner/output"
  env RUNNER_TEMP="$tmp/runner" GITHUB_PATH="$tmp/runner/path" GITHUB_OUTPUT="$tmp/runner/output" \
    VXC_DOWNLOAD_BASE="file://$tmp/rel" RUNNER_OS=Linux RUNNER_ARCH=X64 VXC_VERSION= VXC_ACTION_REF= "$@" \
    bash "$here/install.sh" >/dev/null 2>"$tmp/runner/err"
}

install_with VXC_VERSION=$v || fail "install of a listed archive"
grep -qx "version=$v" "$tmp/runner/output" || fail "version output"
[[ $("$(cat "$tmp/runner/path")/vxc" x) == "vxc x" ]] || fail "vxc on GITHUB_PATH"
[[ -x $(cat "$tmp/runner/path")/vxc-typed ]] || fail "vxc-typed installed"
install_with VXC_ACTION_REF=v$v || fail "version from the action tag"
grep -qx "version=$v" "$tmp/runner/output" || fail "version output from the action tag"
if install_with VXC_ACTION_REF=0123456789abcdef0123456789abcdef01234567; then fail "a commit ref without a version accepted"; fi
grep -q 'set the version input' "$tmp/runner/err" || fail "commit ref message"
if install_with VXC_VERSION=$v RUNNER_OS=Windows; then fail "Windows accepted"; fi
if install_with VXC_VERSION=1.2.3; then fail "a missing release accepted"; fi
printf 'x' >>"$tmp/rel/v$v/vxc_${v}_linux_amd64.tar.gz"
if install_with VXC_VERSION=$v; then fail "an archive that does not match SHA256SUMS accepted"; fi
grep -q 'does not match' "$tmp/runner/err" || fail "checksum message"

printf '#!/bin/sh\nprintf "%%s\\n" "$@" >"$VXC_TEST_ARGS"\n' >"$tmp/fake/vxc"
cat >"$tmp/fake/gh" <<'GH'
#!/bin/sh
printf 'diff --git a/sub/a.go b/sub/a.go\n--- a/sub/a.go\n+++ b/sub/a.go\n@@ -1,0 +2,1 @@\n+x\ndiff --git a/top.go b/top.go\n--- a/top.go\n+++ b/top.go\n@@ -1,0 +2,1 @@\n+y\n'
GH
chmod +x "$tmp/fake/vxc" "$tmp/fake/gh"
repo=$tmp/repo
mkdir -p "$repo/sub"
git -C "$repo" init -q
first=$(git -C "$repo" commit-tree -m one "$(git -C "$repo" write-tree)")
git -C "$repo" update-ref HEAD "$(git -C "$repo" commit-tree -p "$first" -m two "$(git -C "$repo" write-tree)")"

run_in() {
  local dir=$1
  shift
  mkdir -p "$tmp/runner"
  (cd "$dir" && env PATH="$tmp/fake:$PATH" RUNNER_TEMP="$tmp/runner" VXC_TEST_ARGS="$tmp/args" GITHUB_REPOSITORY=o/r \
    VXC_ARGS= VXC_ONLY_NEW=false VXC_CACHE=false VXC_CACHE_DIR="$tmp/cache" VXC_EVENT= VXC_PR= VXC_BEFORE= "$@" \
    bash "$here/run.sh" >"$tmp/runner/out")
}
args() { tr '\n' ' ' <"$tmp/args" | sed 's/ $//'; }

run_in "$repo"
[[ $(args) == "lint -format github" ]] || fail "plain run: $(args)"
run_in "$repo" VXC_CACHE=true VXC_ARGS="-full-parse ./pkg"
[[ $(args) == "lint -format github -cache-dir $tmp/cache -full-parse ./pkg" ]] || fail "cache and args: $(args)"
run_in "$repo/sub" VXC_ONLY_NEW=true VXC_EVENT=pull_request VXC_PR=7
[[ $(args) == "lint -format github -new-from-patch $tmp/runner/vxc-pull-request.patch" ]] || fail "pull request: $(args)"
grep -qx '+++ b/a.go' "$tmp/runner/vxc-pull-request.patch" || fail "patch path not relative to the working directory"
grep -q 'top.go$' "$tmp/runner/vxc-pull-request.patch" && grep -q '^+++ b/top.go' "$tmp/runner/vxc-pull-request.patch" && fail "a file outside the working directory kept as if inside it"
grep -qx '+++ /dev/null' "$tmp/runner/vxc-pull-request.patch" || fail "a file outside the working directory not dropped"
run_in "$repo" VXC_ONLY_NEW=true VXC_EVENT=pull_request VXC_PR=7
grep -qx '+++ b/sub/a.go' "$tmp/runner/vxc-pull-request.patch" || fail "patch changed at the repository root"
run_in "$repo" VXC_ONLY_NEW=true VXC_EVENT=push VXC_BEFORE="$first"
[[ $(args) == "lint -format github -new-from-rev $first" ]] || fail "push: $(args)"
run_in "$repo" VXC_ONLY_NEW=true VXC_EVENT=push VXC_BEFORE=1111111111111111111111111111111111111111
[[ $(args) == "lint -format github" ]] || fail "push with an unreachable previous commit: $(args)"
grep -q 'cannot be fetched' "$tmp/runner/out" || fail "unreachable previous commit notice"
run_in "$repo" VXC_ONLY_NEW=true VXC_EVENT=push VXC_BEFORE=0000000000000000000000000000000000000000
[[ $(args) == "lint -format github" ]] || fail "first push: $(args)"
grep -q '::notice' "$tmp/runner/out" || fail "first push notice"
run_in "$repo" VXC_ONLY_NEW=true VXC_EVENT=schedule
[[ $(args) == "lint -format github" ]] || fail "schedule: $(args)"
echo ok
