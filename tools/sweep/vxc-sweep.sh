#!/usr/bin/env bash
# Nightly sweep: a rotating slice of the corpus manifest through vxcorpus run, a fuzz pass per tool, a report,
# and one GitHub issue per new difference. The resource box (CPU, memory, nice) is the systemd unit's, not this script's.
# Usage: vxc-sweep.sh [--dry-run]    dry run: no clone, no build, no gh issue create, the report says what it would do.
# Environment overrides (the tests use them): SWEEP_SKIP_BUILD=1 skips the clone, the builds, the seeds and the vxlint fuzz, SWEEP_HOME, SWEEP_SLICE, SWEEP_FUZZ_SECS, SWEEP_REPO, SWEEP_MANIFEST, VXCORPUS, GH.
set -euo pipefail
unset GOWORK

dry=0
[[ ${1:-} == --dry-run ]] && dry=1
home=${SWEEP_HOME:-$HOME/.cache/vxc-sweep}
slice=${SWEEP_SLICE:-100}
fuzz_secs=${SWEEP_FUZZ_SECS:-600}
repo_url=${SWEEP_REPO:-https://github.com/versatile-sh/vxc.git}
gh=${GH:-gh}
skip_build=${SWEEP_SKIP_BUILD:-0}
slug=versatile-sh/vxc
src=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
manifest=${SWEEP_MANIFEST:-$src/manifest.jsonl}
known=${SWEEP_KNOWN:-$src/known-differences.txt}
day=$(date +%F)
report=$home/reports/$day
work=$home/work
cursor=$home/cursor
vxcorpus=${VXCORPUS:-$home/bin/vxcorpus}

mkdir -p "$report" "$work" "$home/bin"
results=$report/results.jsonl
: >"$results"
say() { printf '%s\n' "$*" | tee -a "$report/log.txt" >&2; }

total=$(wc -l <"$manifest")
from=$(cat "$cursor" 2>/dev/null || echo 0)
((from < total)) || from=0
to=$((from + slice))
((to <= total)) || to=$total
say "sweep $day: manifest modules $from..$((to - 1)) of $total"

if ((dry == 0 && skip_build == 0)); then
	if [[ -d $work/wt/.git ]]; then git -C "$work/wt" fetch -q origin main && git -C "$work/wt" reset -q --hard origin/main; else git clone -q --depth 1 "$repo_url" "$work/wt"; fi
	(cd "$work/wt" && (cd bench && go build -o "$home/bin/vxcorpus" ./cmd/vxcorpus) && go build -o "$home/bin/vxfmt" ./fmt/cmd/vxfmt &&
		go build -o "$home/bin/vxtest" ./test/cmd/vxtest && go build -o "$home/bin/vxlint" ./lint/cmd/vxlint &&
		(cd fmt && go test -c -tags parity -o "$home/bin/fmtparity.test" ./internal/paritytest) &&
		(cd lint && go test -c -tags parity -o "$home/bin/lintparity.test" ./internal/paritytest))
fi

wipe() { rm -rf "$work/mods" "$work/modcache" "$work/gocache" "$work/fmtwork" "$work/seeds"; mkdir -p "$work/mods"; }
mkdir -p "$work/mods"

for ((i = from; i < to; i++)); do
	if ((dry)); then say "dry run: would run manifest index $i"; else
		"$vxcorpus" run -work "$work" -bin "$home/bin" -tools "${SWEEP_TOOLS:-$HOME/.cache/vxc-corpus/tools}" -manifest "$manifest" -results "$results" -from "$i" -to "$((i + 1))" 2>>"$report/run.log" || say "module $i: vxcorpus run failed"
	fi
	wipe
done
if ((to >= total)); then echo 0 >"$cursor"; else echo "$to" >"$cursor"; fi

seeds=$home/seeds
if ((dry == 0 && skip_build == 0)) && [[ ! -d $seeds ]]; then
	mkdir -p "$seeds"
	find "$(go env GOROOT)/src/go" "$(go env GOROOT)/src/net/http" -type f -name '*.go' -size -24k | shuf -n 300 --random-source=<(yes) | while read -r f; do cp "$f" "$seeds/$(echo "$f" | tr / _)"; done
fi
fuzz() {
	local tool=$1 peer=$2
	if ((dry)); then say "dry run: would fuzz $tool vs $peer for ${fuzz_secs}s"; return; fi
	"$vxcorpus" fuzz -tool "$tool" -peer "$peer" -vxfmt "$home/bin/vxfmt" -seeds "$seeds" -repros "$report/repros" -secs "$fuzz_secs" >>"$results" 2>>"$report/run.log" || say "fuzz $tool failed"
}
mkdir -p "$report/repros"
fuzz parser go/parser
fuzz fmt gofmt
if ((dry == 0 && skip_build == 0)); then
	(cd "$work/wt" && go test -run '^$' -fuzz FuzzRule -fuzztime "${fuzz_secs}s" ./lint/rules/doccomment >"$report/fuzz-vxlint.log" 2>&1) ||
		jq -nc '{module:"vxlint fuzz",version:"",tool:"vxlint fuzz",peer:"go test -fuzz",status:"crash",detail:"FuzzRule failed, see fuzz-vxlint.log"}' >>"$results"
fi

# A difference is a diff or crash row; its fingerprint is the tool, the peer and the module path, so a new version of the same module is not new.
fingerprint() { printf '%s' "$1" | sha1sum | cut -c1-12; }
{
	echo "# Sweep $day"
	echo
	echo "Slice: manifest $from..$((to - 1)) of $total. Fuzz: ${fuzz_secs}s per tool (parser, fmt, vxlint doccomment; vxtest has no fuzz target)."
	echo
	echo "| Tool | Peer | Rows | Diff | Crash |"
	echo "|---|---|---:|---:|---:|"
	jq -rs 'group_by([.tool,.peer])[] | "| \(.[0].tool) | \(.[0].peer) | \(length) | \(map(select(.status=="diff"))|length) | \(map(select(.status=="crash"))|length) |"' "$results"
} >"$report/report.md"

open=$("$gh" issue list -R "$slug" --label sweep --state open --limit 500 --json title -q '.[].title' 2>/dev/null || true)
((dry)) || "$gh" label create sweep -R "$slug" --description "Nightly sweep difference" --color d93f0b >/dev/null 2>&1 || true
new=0
while IFS=$'\t' read -r tool peer module status detail; do
	fp=$(fingerprint "$tool|$peer|$module")
	grep -qxF "$fp" "$known" 2>/dev/null && continue
	grep -qF "[fp:$fp]" <<<"$open" && continue
	title="sweep: $tool vs $peer differs on $module [fp:$fp]"
	body="The nightly sweep of $day found a $status of $tool against $peer on $module.\n\nDetail: $detail\n\nReport: $report/report.md. If it is expected, add $fp to tools/sweep/known-differences.txt; otherwise fix it or list it in the tool's DIVERGENCES.md."
	new=$((new + 1))
	echo "- $title" >>"$report/new-differences.md"
	if ((dry)); then say "dry run: would open issue: $title"; else printf '%b' "$body" | "$gh" issue create -R "$slug" --label sweep --title "$title" --body-file - >/dev/null; fi
	open+=$'\n'"$title"
done < <(jq -r 'select(.status=="diff" or .status=="crash") | [.tool,.peer,(if (.module // "") == "" then "fuzz" else .module end),.status,((.detail // (.diffs // [] | first) // "") | gsub("[\\t\\n]";" ") | .[0:300])] | @tsv' "$results")
say "new differences: $new"
