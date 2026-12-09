#!/bin/sh
set -eu
cd "$(git rev-parse --show-toplevel)"
here=$(pwd)
[ -z "${TMPDIR:-}" ] || mkdir -p "$TMPDIR"
common=$(cd "$(git rev-parse --git-common-dir)" && pwd)
full=false
[ "${1:-}" = --full ] && { full=true; shift; }
head=""; base=""; rider=false
case "${1:-}" in
  --head)
    head=$(git rev-parse --verify "$2^{commit}"); [ "${3:-}" = --base ] && base=$(git rev-parse --verify "$4^{commit}")
    [ "${5:-}" = --base-ref ] && case "$6" in train/*) rider=true ;; esac ;;
  *)
    set -- $(gh pr view ${1:+"$1"} --json number,headRefOid,baseRefName --jq '"\(.number) \(.headRefOid) \(.baseRefName)"')
    git fetch -q origin "$3" "+refs/pull/$1/head:refs/merge-check/pr-$1"
    head=$2; base=$(git rev-parse "origin/$3")
    case "$3" in train/*) rider=true ;; esac ;;
esac
[ -n "$base" ] || { git fetch -q origin main; base=$(git rev-parse origin/main); }
if [ -f "$common/info/attributes" ] && grep -Eq '(^|[[:space:]])merge=' "$common/info/attributes"; then
  echo "merge-check: refusing to run: $common/info/attributes sets a merge= driver that GitHub ignores and that can hide a conflict; remove those lines and run again" >&2
  exit 2
fi
mkdir -p "$common/merge-check"
report="$common/merge-check/$head.json"
wt="$common/merge-check/wt-$head"
log="$common/merge-check/$head.log"
git worktree remove --force "$wt" 2>/dev/null || true
git worktree add -q --detach "$wt" "$base"
trap 'rm -f "$log"; git worktree remove --force "$wt" 2>/dev/null || rm -rf "$wt"' EXIT INT TERM

paths=$(git -c core.quotePath=false diff --name-only "$base...$head" 2>/dev/null || git -c core.quotePath=false diff --name-only "$base" "$head")
checks=""; ok=true
record() { checks="$checks${checks:+,}\"$(printf '%s' "$1" | tr '\t\n' '  ' | tr -d '\000-\010\013-\037' | sed 's/\\/\\\\/g; s/"/\\"/g')\""; case "$1" in *FAIL*) ok=false; echo "merge-check: $1" >&2 ;; esac; }
first() { grep -v '^[[:space:]]*$' "$1" | head -n "${2:-5}" | tr '\t' ' ' | tr -d '\r' | awk 'NR > 1 { printf " | " } { printf "%s", $0 }'; }

if git -C "$wt" -c core.attributesFile=/dev/null -c user.name=merge-check -c user.email=merge-check@localhost -c rerere.enabled=false merge -q --no-ff --no-edit "$head" >"$log" 2>&1; then
  record "merge: ok"
elif unmerged=$(git -C "$wt" diff --name-only --diff-filter=U) && [ -n "$unmerged" ]; then
  record "merge: FAIL conflicts with $base in $(printf '%s\n' "$unmerged" | head -n 5 | paste -sd' ' -)"
else
  cat "$log" >&2
  record "merge: FAIL git merge: $(first "$log" 3)"
fi

if [ $ok = true ] && [ $full = false ] && [ -n "$paths" ]; then
  if printf '%s\n' "$paths" | (cd "$wt" && xargs -r -d '\n' "$here/tools/no-binaries.sh") >"$log" 2>&1; then record "no-binaries: ok"; else cat "$log" >&2; record "no-binaries: FAIL $(first "$log")"; fi
  if (cd "$wt" && "$here/tools/no-decision-docs.sh") >"$log" 2>&1; then record "no-decision-docs: ok"; else cat "$log" >&2; record "no-decision-docs: FAIL $(first "$log")"; fi
  if (cd "$wt" && mise trust -q mise.toml >/dev/null 2>&1; mise run changes:check) >"$log" 2>&1; then record "changes: ok"; else cat "$log" >&2; record "changes: FAIL $(first "$log")"; fi
fi

if [ $ok = true ] && printf '%s\n' "$paths" | grep -Eq '\.go$|(^|/)go\.(mod|sum|work)$'; then
  if (cd "$wt" && mise trust -q mise.toml >/dev/null 2>&1; mise run build:all) >&2; then record "build: ok"; else record "build: FAIL go build ./... on the merge result"; fi
fi

if [ $ok = true ] && printf '%s\n' "$paths" | grep -Eq '\.go$|^(mise\.toml|\.config/lint/)'; then
  if (cd "$wt" && mise trust -q mise.toml >/dev/null 2>&1; mise run lint:gate) >&2; then record "lint: ok"; else record "lint: FAIL on the merge result"; fi
fi

if [ $ok = true ] && [ $full = false ] && printf '%s\n' "$paths" | grep -Eq '(^|/)go\.(mod|sum|work)$|^NOTICE$|(^|/)(LICEN[CS]E|COPYING)[^/]*$|^tools/licence-|^docs/site/(package\.json|bun\.lock|src/third-party\.ts)$'; then
  if (cd "$wt" && mise trust -q mise.toml >/dev/null 2>&1; mise run licence) >"$log" 2>&1; then record "licence: ok"; else cat "$log" >&2; record "licence: FAIL $(first "$log")"; fi
fi

before_lint=$ok
go_lint_config=false
if printf '%s\n' "$paths" | grep -Eq '^\.config/lint/|(^|/)go\.(mod|sum|work)$' || git diff "$base...$head" -- mise.toml | grep -E '^[-+][^-+]' | grep -Eq 'vlint|golangci|go-lint'; then go_lint_config=true; fi
lint_mods=""
for m in kit lint bench fmt parser test; do
  if [ $go_lint_config = true ] || printf '%s\n' "$paths" | grep -Eq "^$m/.*\.go\$"; then lint_mods="$lint_mods $m"; fi
done

if [ $ok = true ] && [ $full = false ] && [ -n "$lint_mods" ]; then
  failed=""
  for m in $lint_mods; do
    if [ $go_lint_config = true ]; then since=""; else since="--new-from-rev $base"; fi
    (cd "$wt/$m" && mise trust -q "$wt/mise.toml" >/dev/null 2>&1; mise exec -- golangci-lint run --allow-parallel-runners -c ../.config/lint/.golangci.yml $since ./...) >"$log" 2>&1 || { cat "$log" >&2; failed="$failed $m: $(first "$log")"; }
  done
  if [ -z "$failed" ]; then record "golangci: ok"; else record "golangci: FAIL$failed"; fi
  if [ $go_lint_config = true ]; then
    pkgs=$(for m in $lint_mods; do echo "./$m/..."; done)
  else
    pkgs=$(printf '%s\n' "$paths" | grep -E "^($(echo $lint_mods | tr ' ' '|'))/.*\.go\$" | while IFS= read -r p; do d=$(dirname "$p"); case "/$d/" in */testdata/*) continue ;; esac; for f in "$wt/$d"/*.go; do [ -e "$f" ] && echo "./$d"; break; done; done | sort -u)
  fi
  if [ -z "$pkgs" ]; then record "vlint: ok (no package)"
  else
    vlint_ok=true
    if [ -f "$wt/bench/go.work" ]; then
      root_pkgs=$(printf '%s\n' "$pkgs" | grep -Ev '^\./bench(/|$)' || true)
      bench_pkgs=$(printf '%s\n' "$pkgs" | grep -E '^\./bench(/|$)' || true)
      if [ -n "$root_pkgs" ]; then
        (cd "$wt" && mise trust -q mise.toml >/dev/null 2>&1; mise exec -- vlint $root_pkgs) >"$log" 2>&1 || vlint_ok=false
      fi
      if [ $vlint_ok = true ] && [ -n "$bench_pkgs" ]; then
        (cd "$wt" && mise trust -q mise.toml >/dev/null 2>&1; GOWORK="$wt/bench/go.work" mise exec -- vlint $bench_pkgs) >"$log" 2>&1 || vlint_ok=false
      fi
    else
      (cd "$wt" && mise trust -q mise.toml >/dev/null 2>&1; mise exec -- vlint $pkgs) >"$log" 2>&1 || vlint_ok=false
    fi
    if [ $vlint_ok = true ]; then record "vlint: ok ($(printf '%s\n' "$pkgs" | grep -c .) packages)"
    else cat "$log" >&2; record "vlint: FAIL $(first "$log")"; fi
  fi
fi

if [ $before_lint = true ] && [ $full = false ] && [ -n "$paths" ]; then
  semgrep_run=""
  if command -v jq >/dev/null 2>&1; then semgrep_run=$(cd "$wt" && mise trust -q mise.toml >/dev/null 2>&1; mise tasks info semgrep --json | jq -r '.run[0]' | sed "s#origin/main#$base#g") || true; fi
  if ! command -v jq >/dev/null 2>&1; then record "semgrep: FAIL jq is not installed, and the semgrep task of mise.toml is read with it"
  elif [ -z "$semgrep_run" ] || [ "$semgrep_run" = null ]; then record "semgrep: FAIL no semgrep task in mise.toml of the merge result"
  elif (cd "$wt" && mise exec -- sh -c "$semgrep_run") >"$log" 2>&1; then record "semgrep: ok"
  else
    cat "$log" >&2
    grep -E '❯|^[[:space:]]+[A-Za-z0-9_./-]+\.[A-Za-z0-9]+$' "$log" | sed 's/^[[:space:]]*//' >"$log.hits" || true
    [ -s "$log.hits" ] || cp "$log" "$log.hits"
    record "semgrep: FAIL $(first "$log.hits")"
    rm -f "$log.hits"
  fi
fi

site_run=false
if printf '%s\n' "$paths" | grep -Eq -e '^docs/site/' -f docs/site/scripts/generate.inputs; then site_run=true; fi

if [ $ok = true ] && [ $site_run = true ] && [ $rider = true ] && [ $full = false ]; then
  record "site:generated: skipped (train rider: the train's --full check regenerates the site pages)"
elif [ $ok = true ] && [ $site_run = true ]; then
  if (cd "$wt" && mise trust -q mise.toml >/dev/null 2>&1; mise run site:check:fast) >&2; then :; else record "site:check: FAIL on the merge result"; fi
fi

verify_pending=""
if printf '%s\n' "$paths" | grep -Eq '^docs/site/(app|src|public)/|\.css$'; then
  verify="$common/site-verify/$head/report.json"
  if [ -f "$verify" ] && grep -q '"ok":true' "$verify"; then verify_pending="site:verify: ok"; else record "site:verify: FAIL no passing browser report for $head; check out the PR head and run tools/site-verify.sh"; fi
fi

if [ $ok = true ] && [ $full = false ] && [ $rider = true ]; then
  record "reports: skipped (train rider: the train's --full check rebuilds the report)"
elif [ $ok = true ] && [ $full = false ]; then
  if (cd "$wt" && mise trust -q mise.toml >/dev/null 2>&1; mise exec -- sh -c 'node docs/benchmarks/src/verdicts.mjs --check && (cd docs/assets/src && npm ci --silent) && node docs/benchmarks/src/build-report.mjs >/dev/null && git diff --exit-code --quiet docs/benchmarks/index.html') >&2; then record "reports: ok"; else record "reports: FAIL docs/benchmarks is stale on the merge result: run node docs/benchmarks/src/verdicts.mjs and node docs/benchmarks/src/build-report.mjs"; fi
fi

if [ $ok = true ] && [ $full = true ]; then
  if (cd "$wt" && mise trust -q mise.toml >/dev/null 2>&1; mise run check:gate) >&2; then record "check: ok (full)"; else record "check: FAIL mise run check:gate on the merge result"; fi
elif [ $ok = true ]; then
  tested=$(printf '%s\n' "$paths" | (cd "$wt" && mise trust -q mise.toml >/dev/null 2>&1; mise exec -- "$here/tools/changed-modules.sh" "$wt"))
  picked=0; total=0
  for m in $tested; do
    sel=$(printf '%s\n' "$paths" | (cd "$wt" && mise exec -- "$here/tools/affected-packages.sh" "$wt" "$m")) || sel=$(printf '0 0\n./...')
    counts=$(printf '%s\n' "$sel" | sed -n 1p)
    args=$(printf '%s\n' "$sel" | sed 1d)
    picked=$((picked + ${counts% *})); total=$((total + ${counts#* }))
    echo "merge-check: $m tests ${counts% *} of ${counts#* } packages" >&2
    [ -z "$args" ] || (cd "$wt/$m" && mise exec -- go test -count=1 -timeout 30m $args) >&2 || { record "test: FAIL $m"; break; }
  done
  [ -z "$tested" ] || [ $ok = false ] || record "test: ok ($picked of $total packages)"
fi

if [ $ok = true ] && [ $site_run = true ] && [ $full = false ]; then
  if (cd "$wt" && mise trust -q mise.toml >/dev/null 2>&1; mise run site:check:rest) >&2; then record "site:check: ok"; else record "site:check: FAIL on the merge result"; fi
fi

if [ -n "$verify_pending" ]; then record "$verify_pending"; fi

printf '{"head":"%s","base":"%s","ok":%s,"checks":[%s],"paths":%s%s}\n' "$head" "$base" "$ok" "$checks" "$(printf '%s\n' "$paths" | grep -c .)" "$([ $full = true ] && echo ',"full":true')" >"$report"
echo "merge-check: $([ $ok = true ] && echo passed || echo FAILED), report $report"
[ $ok = true ]
