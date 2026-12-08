#!/usr/bin/env bash
set -euo pipefail
bin=$1
shift
here=$(cd "$(dirname "$0")" && pwd)
cd "$here"
[[ $# -gt 0 ]] || set -- *.yml
for cfg in "$@"; do
  root=$(mktemp -d)
  cp -R src/. "$root"
  cp "$cfg" "$root/.golangci.yml"
  git -C "$root" init -q
  wd=$(sed -n 's/^# run from: //p' "$cfg")
  set +e
  (cd "$root/$wd" && "$bin" run ./... >"$root.stdout" 2>/dev/null)
  status=$?
  set -e
  {
    printf -- '-- exit --\n%s\n-- stdout --\n' "$status"
    cat "$root.stdout"
    (cd "$root" && find . -path '*/reports/*' -type f | sed 's|^\./||' | LC_ALL=C sort) | while read -r f; do
      printf -- '-- %s --\n' "$f"
      cat "$root/$f"
      printf '\n'
    done
  } | sed "s|$root|<ROOT>|g" >"${cfg%.yml}.peer"
  rm -rf "$root" "$root.stdout"
done
