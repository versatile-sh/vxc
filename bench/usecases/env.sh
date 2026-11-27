U=${VX_USECASES:-$HOME/.cache/gvl-bench/usecases}
LOCK=${VX_LOCK:-$HOME/.cache/gvl-bench/measure.lock}
HERE=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
CFG=$HERE/golangci-equal.yml
VXLINT=${VXLINT:-$U/bin/vxlint}
VXBENCH=${VXBENCH:-$U/bin/vxbench}
RULES=no-init,forbid-call,deny-import
export GOMAXPROCS=4 GOFLAGS= GOTOOLCHAIN=local
mkdir -p "$U/out" "$U/cache"
gl() { echo "golangci-lint run --allow-parallel-runners -c $CFG --output.text.print-issued-lines=false --output.text.colors=false --path-mode abs"; }
load() { cut -d' ' -f1-3 /proc/loadavg; }
export GOTMPDIR=$U/tmp TMPDIR=$U/tmp VXLINT RULES
mkdir -p "$U/tmp"
SESSION=${VX_SESSION:-usecases-$(date -u +%F)}
HIST=$U/out/history.jsonl
vxdirs() { echo "$HERE/vx-dirs.sh $*"; }
gldirs() { local a=""; for d in "$@"; do a="$a ./$d/..."; done; echo "$(gl)$a"; }
cover() { printf '%s\n' "$@" | xargs -n1 dirname | LC_ALL=C sort -u | awk '{if(p!="" && index($0,p"/")==1) next; print; p=$0}'; }
lk() { if [ -n "${VX_LOCKED:-}" ]; then "$@"; else flock "$LOCK" env VX_LOCKED=1 "$@"; fi; }
