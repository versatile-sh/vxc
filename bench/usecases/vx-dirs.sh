#!/bin/bash
rc=0
for d in "$@"; do
  "$VXLINT" -rules "$RULES" "$d" || { s=$?; [ $s -gt $rc ] && rc=$s; }
done
exit $rc
