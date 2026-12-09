#!/usr/bin/env bash
# Dry-run and stubbed-gh checks: slice rotation and wrap, per-module cleanup, issue dedupe and the known-differences filter.
set -euo pipefail
src=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
t=$(mktemp -d)
trap 'rm -rf "$t"' EXIT
fail() { echo "FAIL: $*" >&2; cat "$t/live.out" >&2 2>/dev/null; exit 1; }

for i in 1 2 3 4 5; do echo "{\"module\":\"m$i\",\"version\":\"v1\"}"; done >"$t/manifest.jsonl"

cat >"$t/vxcorpus" <<'STUB'
#!/usr/bin/env bash
# run: record the index and leave a download, one diff row for module m2; fuzz: no output.
[[ $1 == run ]] || exit 0
while (($#)); do case $1 in -from) from=$2;; -results) res=$2;; -work) w=$2;; esac; shift; done
mkdir -p "$w/mods/x" "$w/modcache"; echo dl >"$w/modcache/file"
echo "ran $from" >>"$w/../ran.txt"
[[ $from == 1 ]] && echo '{"module":"m2","version":"v1","tool":"vxfmt","peer":"gofmt","status":"diff","diffs":["a.go"]}' >>"$res"
exit 0
STUB
cat >"$t/gh" <<'STUB'
#!/usr/bin/env bash
echo "$*" >>"$GH_LOG"
if [[ "$1 $2" == "issue list" ]]; then cat "$GH_OPEN"; fi
exit 0
STUB
chmod +x "$t/vxcorpus" "$t/gh"
export SWEEP_HOME=$t/home SWEEP_SLICE=2 SWEEP_MANIFEST=$t/manifest.jsonl SWEEP_KNOWN=$t/known VXCORPUS=$t/vxcorpus GH=$t/gh GH_LOG=$t/gh.log GH_OPEN=$t/open
: >"$t/known"; : >"$t/open"; : >"$t/gh.log"
run() { "$src/vxc-sweep.sh" --dry-run 2>&1; }

out=$(run); grep -q "modules 0..1 of 5" <<<"$out" || fail "first slice: $out"
[[ $(cat "$t/home/cursor") == 2 ]] || fail "cursor after first slice"
out=$(run); grep -q "modules 2..3 of 5" <<<"$out" || fail "second slice"
out=$(run); grep -q "modules 4..4 of 5" <<<"$out" || fail "last slice is short"
[[ $(cat "$t/home/cursor") == 0 ]] || fail "cursor wraps"
out=$(run); grep -q "modules 0..1 of 5" <<<"$out" || fail "rotation restarts"

export SWEEP_SKIP_BUILD=1
live() { "$src/vxc-sweep.sh" >"$t/live.out" 2>&1; }
echo 0 >"$t/home/cursor"
live || fail "live pass failed"
[[ -z $(ls -A "$t/home/work/mods" 2>/dev/null) && ! -e $t/home/work/modcache ]] || fail "downloads not deleted after the module"
[[ $(grep -c '^ran' "$t/home/ran.txt") == 2 ]] || fail "slice size"
grep -q "issue create" "$t/gh.log" || fail "no issue for the new difference"
fp=$(grep -o 'fp:[0-9a-f]*' "$t/gh.log" | head -1 | cut -d: -f2)
[[ -n $fp ]] || fail "issue title has no fingerprint"

: >"$t/gh.log"; echo "sweep: vxfmt vs gofmt differs on m2 [fp:$fp]" >"$t/open"; echo 0 >"$t/home/cursor"
live; grep -q "issue create" "$t/gh.log" && fail "duplicate issue opened"
: >"$t/gh.log"; : >"$t/open"; echo "$fp" >"$t/known"; echo 0 >"$t/home/cursor"
live; grep -q "issue create" "$t/gh.log" && fail "known difference opened an issue"
echo "sweep tests passed"
