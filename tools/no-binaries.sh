#!/usr/bin/env bash
set -euo pipefail
cd "$(git rev-parse --show-toplevel)"
if [ $# -gt 0 ]; then files=("$@"); else mapfile -t files < <(git ls-files); fi
bad=0
for f in "${files[@]}"; do
  mode=$(git ls-files -s -- "$f" | cut -d' ' -f1)
  if [ "$mode" = 120000 ]; then echo "committed symlink: $f" >&2; bad=1; continue; fi
  [ -f "$f" ] || continue
  if [ "$mode" = 100755 ] && [ "$(head -c 2 "$f")" != "#!" ]; then echo "executable bit on a non-script: $f" >&2; bad=1; fi
  case "$f" in */testdata/*|testdata/*) continue ;; esac
  magic=$(head -c 4 "$f" | od -An -tx1 | tr -d ' \n')
  case "$magic" in
    7f454c46|cffaedfe|cefaedfe|feedface|feedfacf|cafebabe) echo "committed executable: $f" >&2; bad=1; continue ;;
  esac
  if [ "$(stat -c %s "$f")" -gt 1048576 ] && ! grep -Iq . "$f"; then echo "committed binary over 1 MB: $f" >&2; bad=1; fi
done
exit $bad
