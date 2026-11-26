#!/bin/sh
set -eu
guard=$(cd "$(dirname "$0")" && pwd)/golangci-parallel.sh
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
mkdir -p "$tmp/tools"
printf '[tasks.lint]\nrun = "cd kit && golangci-lint run --allow-parallel-runners -c x ./..."\n' >"$tmp/mise.toml"
printf '#!/bin/sh\ngolangci-lint run --allow-parallel-runners ./...\n' >"$tmp/tools/ok.sh"
"$guard" "$tmp" || { echo "FAIL: flagged invocations refused" >&2; exit 1; }
expect_refused() {
  if "$guard" "$tmp" 2>/dev/null; then echo "FAIL: $1 accepted" >&2; exit 1; fi
}
printf '[tasks.lint]\nrun = "cd kit && golangci-lint run -c x ./..."\n' >"$tmp/mise.toml"
expect_refused "mise.toml invocation without the flag"
printf '[tasks.lint]\nrun = "cd kit && golangci-lint run --allow-parallel-runners -c x ./..."\n' >"$tmp/mise.toml"
printf '#!/bin/sh\ngolangci-lint run ./...\n' >"$tmp/tools/bad.sh"
expect_refused "tools/*.sh invocation without the flag"
rm "$tmp/tools/bad.sh"
printf 'const cmd = ["golangci-lint", "run", "./..."];\n' >"$tmp/tools/bad.ts"
expect_refused "tools/*.ts array invocation without the flag"
rm "$tmp/tools/bad.ts"
printf 'const cmd = ["golangci-lint", "run", "--allow-parallel-runners", "./..."];\n' >"$tmp/tools/ok.ts"
"$guard" "$tmp" || { echo "FAIL: flagged TS invocation refused" >&2; exit 1; }
echo ok
