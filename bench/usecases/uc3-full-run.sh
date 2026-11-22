#!/bin/bash
set -euo pipefail
source "$(dirname "$0")/env.sh"
[ -n "${VX_LOCKED:-}" ] || exec flock "$LOCK" env VX_LOCKED=1 "$0"
c=${UC3_CORPUS:-kubernetes}
W=$U/work/$c
git -C "$W" checkout -q --detach "${UC3_COMMIT:-43cbb94ee84}"
export GOCACHE=$U/cache/$c-full-go GOLANGCI_LINT_CACHE=$U/cache/$c-full-gl
(cd "$W" && lk "$HERE/parity.sh" "uc3-$c" .) | tee "$U/out/uc3-$c.parity"
findings=$(grep -oE 'findings [0-9]+' "$U/out/uc3-$c.parity" | cut -d' ' -f2)
for mode in ${UC3_MODES:-warm cold}; do
  reset=$HERE/reset-result.sh runs=${UC3_WARM_RUNS:-20} warm=1
  [ "$mode" = cold ] && reset=$HERE/reset-cold.sh runs=${UC3_COLD_RUNS:-3} warm=0
  (cd "$HERE" && lk "$VXBENCH" compare -runs "$runs" -warmup "$warm" -dir "$W" -corpus "$c" -rules "$RULES" -findings "$findings" -mode "$mode" \
    -reset-a "$reset" -a "$(gl) ./..." -b "$VXLINT ${VX_NOCACHE:-} -rules $RULES ." -out "$U/out/uc3-$c-$mode.tsv" \
    -history "$HIST" -session "$SESSION" -note "uc3 monorepo full run, $mode, load $(load)") | tee "$U/out/uc3-$c-$mode.txt"
done
