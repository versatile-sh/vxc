#!/bin/bash
source "$(dirname "$0")/env.sh"
label=$1; shift
norm() { grep -E '^[^ ]+:[0-9]+:[0-9]+: ' "$1" | sed -E "s#^$PWD/##; s/ \((gochecknoinits|forbidigo|depguard)\)\$//" | sort; }
$(gldirs "$@") > "$U/out/$label.gl.txt" 2>&1
glx=$?
"$HERE/vx-dirs.sh" "$@" > "$U/out/$label.vx.txt" 2>&1
diff <(norm "$U/out/$label.gl.txt") <(norm "$U/out/$label.vx.txt") > "$U/out/$label.diff"
d=$?
n=$(norm "$U/out/$label.vx.txt" | wc -l)
echo "parity $label: golangci exit $glx, findings $n, differences $(grep -c '^[<>]' "$U/out/$label.diff")"
exit $d
