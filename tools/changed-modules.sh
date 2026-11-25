#!/bin/sh
set -eu
cd "${1:-$(git rev-parse --show-toplevel)}"
root=$(pwd)
mods=$(go list -m -f '{{.Path}} {{.Dir}}' | sed "s# $root/# #; s# $root\$# .#")
paths=$(cat)
if printf '%s\n' "$paths" | grep -Eq '^(go\.work(\.sum)?|mise\.toml)$'; then
  printf '%s\n' "$mods" | cut -d' ' -f2
  exit 0
fi
sel=""
while read -r path dir; do
  printf '%s\n' "$paths" | grep -q "^$dir/" && sel="$sel $path"
done <<EOM
$mods
EOM
grew=true
while [ $grew = true ]; do
  grew=false
  while read -r path dir; do
    case " $sel " in *" $path "*) continue ;; esac
    for dep in $sel; do
      if grep -Eq "^[[:space:]]*(require[[:space:]]+)?$dep[[:space:]]" "$dir/go.mod"; then sel="$sel $path"; grew=true; break; fi
    done
  done <<EOM
$mods
EOM
done
printf '%s\n' "$mods" | while read -r path dir; do
  case " $sel " in *" $path "*) echo "$dir" ;; esac
done
