#!/bin/sh
set -eu
{
  sed -n '/^use (/,/^)/p' go.work | grep -oE '\./[^ ]+' | sed 's#^\./##'
  [ ! -f bench/go.work ] || echo bench
} | LC_ALL=C sort -u | while read -r dir; do
  printf '%s %s\n' "$(sed -n 's/^module //p' "$dir/go.mod")" "$dir"
done
