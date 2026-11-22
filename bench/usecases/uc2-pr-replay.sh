#!/bin/bash
set -euo pipefail
source "$(dirname "$0")/env.sh"
declare -A HEAD=([prometheus]=06170caae [kubernetes]=43cbb94ee84)
declare -A PRS=(
  [prometheus]="097e4784abcf 930ee31a6ea0 4b8e14e6180f c917766f4df7 7596662af452 90ea94ff44fb 9112ee557750 caebd2cf97a5"
  [kubernetes]="04d3cc7a373 68ceaae5a9d 210e873d74b 1b405bdb4b9"
)
if [ -z "${VX_LOCKED:-}" ]; then
  for c in ${UC2_CORPORA:-prometheus kubernetes}; do UC2_CORPORA=$c lk "$0"; done
  exit
fi
for c in ${UC2_CORPORA:-prometheus kubernetes}; do
  W=$U/work/$c
  export SNAP_GO=$U/cache/$c-snap-go SNAP_GL=$U/cache/$c-snap-gl GOCACHE=$U/cache/$c-pr-go GOLANGCI_LINT_CACHE=$U/cache/$c-pr-gl
  if [ ! -d "$SNAP_GL" ]; then
    git -C "$W" checkout -q --detach "${HEAD[$c]}"
    (cd "$W" && GOCACHE=$SNAP_GO GOLANGCI_LINT_CACHE=$SNAP_GL lk $(gl) ./... > /dev/null 2>&1) || true
  fi
  for pr in ${PRS[$c]}; do
    git -C "$W" checkout -q --detach "$pr"
    for mode in ${UC2_MODES:-cold restored}; do
      label=uc2-$c-$pr-$mode
      reset=$HERE/reset-cold.sh
      [ "$mode" = restored ] && reset=$HERE/reset-restore.sh
      (cd "$HERE" && lk "$VXBENCH" compare -runs 1 -warmup 0 -dir "$W" -corpus "$c" -mode "${mode/restored/warm}" -reset-a "$reset" \
        -a "$HERE/save.sh $U/out/$label.gl.txt $(gl) ./..." -b "$HERE/save.sh $U/out/$label.vx.txt $VXLINT ${VX_NOCACHE:-} -rules $RULES ." \
        -out "$U/out/$label.tsv") > "$U/out/$label.txt"
      echo "$label load $(load)" >> "$U/out/uc2-load.txt"
      tail -n +2 "$U/out/$label.tsv"
    done
  done
  git -C "$W" checkout -q --detach "${HEAD[$c]}"
done
