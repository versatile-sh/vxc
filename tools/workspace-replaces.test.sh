#!/usr/bin/env bash
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd)
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
base=github.com/versatile-sh/vxc
mkdir -p "$tmp"/{kit,lint,bench}
printf 'go 1.27.3\n\nuse (\n\t./kit\n\t./lint\n)\n\nreplace (\n\t%s/kit v0.1.0 => ./kit\n)\n' "$base" >"$tmp/go.work"
printf 'go 1.27.3\n\nuse (\n\t.\n\t../kit\n)\n\nreplace (\n\t%s/kit v0.1.0 => ../kit\n)\n' "$base" >"$tmp/bench/go.work"
printf 'module %s/kit\n' "$base" >"$tmp/kit/go.mod"
printf 'module %s/bench\n\nrequire (\n\t%s/kit v0.1.0 // indirect\n)\n' "$base" "$base" >"$tmp/bench/go.mod"
printf 'module %s/lint\n\nrequire %s/kit v0.1.1-0.20260101000000-abcdefabcdef\n' "$base" "$base" >"$tmp/lint/go.mod"
if "$here/workspace-replaces.sh" "$tmp" 2>"$tmp/log"; then
  echo "FAIL: accepted a pseudo-version go.work does not replace" >&2
  exit 1
fi
grep -qF "go.work does not replace $base/kit v0.1.1-0.20260101000000-abcdefabcdef" "$tmp/log" || { cat "$tmp/log" >&2; exit 1; }
printf 'module %s/lint\n\nrequire %s/kit v0.1.0\n' "$base" "$base" >"$tmp/lint/go.mod"
"$here/workspace-replaces.sh" "$tmp"
"$here/workspace-replaces.sh"
echo ok
