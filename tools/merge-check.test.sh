#!/usr/bin/env bash
set -euo pipefail
script=$(cd "$(dirname "$0")" && pwd)/merge-check.sh
runs=$(grep -n 'go test' "$script" || true)
[ -n "$runs" ] || { echo "FAIL: merge-check.sh runs no go test" >&2; exit 1; }
while IFS= read -r line; do
  case "$line" in
    *'go test -count=1 -timeout 30m '*) ;;
    *) echo "FAIL: go test without -count=1 -timeout 30m: $line" >&2; exit 1 ;;
  esac
done <<<"$runs"
grep -q 'mise run check:gate) >&2' "$script" || { echo "FAIL: --full does not run mise run check:gate" >&2; exit 1; }
sed -n '/^\[tasks."site:check:rest"\]/,/^\[/p' "$(dirname "$script")/../mise.toml" | grep -A1 '^run = \[' | grep -q 'bun install --frozen-lockfile' || { echo "FAIL: site:check:rest does not install its dependencies first, so a train rider that skips site:check:fast runs bun test with none" >&2; exit 1; }
grep -q '\[ \$full = true \] && echo .,"full":true.' "$script" || { echo "FAIL: full key not conditional" >&2; exit 1; }
mise_toml="$(dirname "$script")/../mise.toml"
gate_items=$(awk '/^\[tasks\."check:gate"\]/ { on = 1; next } on && /^\]/ { exit } on && /^[[:space:]]*(\{|")/ { sub(/^[[:space:]]*/, ""); sub(/,[[:space:]]*$/, ""); if ($0 ~ /^\{/) { sub(/^\{ task = "/, ""); sub(/" \}$/, "") } else { sub(/^"/, ""); sub(/"$/, "") } print }' "$mise_toml")
[ -n "$gate_items" ] || { echo "FAIL: no items read from the check:gate task of mise.toml" >&2; exit 1; }
partial_runs=(
  "tools/no-binaries.sh|tools/no-binaries.sh"
  "tools/golangci-parallel.sh|--allow-parallel-runners -c ../.config/lint/.golangci.yml"
  "tools/no-decision-docs.sh|tools/no-decision-docs.sh"
  "licence|mise run licence"
  "lint|mise run lint:gate"
  "test|go test -count=1"
  "node docs/benchmarks/src/verdicts.mjs --check|verdicts.mjs --check"
  "node docs/benchmarks/src/build-report.mjs && git diff --exit-code docs/benchmarks/index.html|build-report.mjs"
  "site:check|site:check:fast"
  "changes:check|mise run changes:check"
  "semgrep|mise tasks info semgrep"
)
full_only=(
  "guards:test|the guard tests run in the merge train"
  "bite|needs a build tag and reads every lint rule from disk"
  "conform:fast|the conformance matrix runs in the merge train"
  "vxparser|the parser fork check runs in the merge train"
  "rust|the Rust probe runs in the merge train"
  "build:cross|the cross-compile of every module for three targets runs in the merge train"
  "standalone|the standalone build of every module runs in the merge train"
  "cd docs/assets/src && npm ci --silent && node readme-lint.mjs|the README lint runs in the merge train"
)
classified=""
for row in "${partial_runs[@]}"; do
  item=${row%%|*}; marker=${row#*|}
  grep -qxF -- "$item" <<<"$gate_items" || { echo "FAIL: partial list names '$item', which check:gate does not run" >&2; exit 1; }
  grep -qF -- "$marker" "$script" || { echo "FAIL: check:gate item '$item' is listed as run by the partial, but merge-check.sh has no '$marker'" >&2; exit 1; }
  classified="$classified$item"$'\n'
done
for row in "${full_only[@]}"; do
  item=${row%%|*}; reason=${row#*|}
  [ -n "$reason" ] || { echo "FAIL: exception '$item' has no reason" >&2; exit 1; }
  grep -qxF -- "$item" <<<"$gate_items" || { echo "FAIL: exception list names '$item', which check:gate does not run" >&2; exit 1; }
  classified="$classified$item"$'\n'
done
while IFS= read -r item; do
  grep -qxF -- "$item" <<<"$classified" || { echo "FAIL: check:gate item '$item' is neither run by the partial nor on the exception list of tools/merge-check.test.sh" >&2; exit 1; }
done <<<"$gate_items"
scratch=$(mktemp -d)
trap 'rm -rf "$scratch"' EXIT
repo="$scratch/repo"
git init -q -b main "$repo"
g() { git -C "$repo" "$@"; }
g config user.name t
g config user.email t@localhost
printf 'a\nb\nc\n' >"$repo/list"
g add list
g commit -qm base
g switch -qc feature
printf 'a\nfeature\nc\n' >"$repo/list"
g commit -qam feature
g switch -q main
printf 'a\nmain\nc\n' >"$repo/list"
g commit -qam main
head=$(g rev-parse feature)
base=$(g rev-parse main)
printf '* merge=union\n' >"$scratch/global-attributes"
printf '[core]\n\tattributesFile = %s\n' "$scratch/global-attributes" >"$scratch/gitconfig"
out=$(cd "$repo" && GIT_CONFIG_GLOBAL="$scratch/gitconfig" "$script" --head "$head" --base "$base" 2>&1) && { echo "FAIL: global merge attributes hid the conflict" >&2; exit 1; }
case "$out" in *"merge: FAIL conflicts with $base in list"*) ;; *) echo "FAIL: global merge=union not neutralised: $out" >&2; exit 1 ;; esac
mkdir -p "$repo/.git/info"
printf 'list merge=union\n' >"$repo/.git/info/attributes"
out=$(cd "$repo" && GIT_CONFIG_GLOBAL=/dev/null "$script" --head "$head" --base "$base" 2>&1) && { echo "FAIL: info/attributes merge=union hid the conflict" >&2; exit 1; }
case "$out" in *'refusing to run'*'info/attributes'*) ;; *) echo "FAIL: info/attributes merge= driver not refused: $out" >&2; exit 1 ;; esac
grep -q 'build-report.mjs >/dev/null && git diff --exit-code --quiet docs/benchmarks/index.html' "$script" || { echo "FAIL: the partial gate does not check the benchmark report" >&2; exit 1; }
grep -q 'verdicts.mjs --check &&' "$script" || { echo "FAIL: the partial gate does not check the verdicts" >&2; exit 1; }
rm -f "$repo/.git/info/attributes"
g config rerere.enabled true
g config rerere.autoUpdate true
g merge -q feature >/dev/null 2>&1 && { echo "FAIL: the fixture did not conflict" >&2; exit 1; }
printf 'a\nresolved\nc\n' >"$repo/list"
g add list
g commit -qm resolved
g reset -q --hard "$base"
out=$(cd "$repo" && GIT_CONFIG_GLOBAL=/dev/null "$script" --head "$head" --base "$base" 2>&1) && { echo "FAIL: a recorded rerere resolution hid the conflict" >&2; exit 1; }
case "$out" in *"merge: FAIL conflicts with $base in list"*) ;; *) echo "FAIL: rerere not neutralised: $out" >&2; exit 1 ;; esac
g config --unset rerere.enabled
g config --unset rerere.autoUpdate
missing="$scratch/no/such/tmp"
out=$(cd "$repo" && TMPDIR="$missing" GIT_CONFIG_GLOBAL=/dev/null "$script" --head "$head" --base "$base" 2>&1) && { echo "FAIL: the conflict passed" >&2; exit 1; }
[ -d "$missing" ] || { echo "FAIL: a missing TMPDIR is not created: $out" >&2; exit 1; }
g switch -q --orphan unrelated
printf 'x\n' >"$repo/other"
g add other
g commit -qm unrelated
orphan=$(g rev-parse unrelated)
g switch -q main
out=$(cd "$repo" && GIT_CONFIG_GLOBAL=/dev/null "$script" --head "$orphan" --base "$base" 2>&1) && { echo "FAIL: an unrelated history merged" >&2; exit 1; }
case "$out" in *conflicts*) echo "FAIL: a git merge error reported as a conflict: $out" >&2; exit 1 ;; esac
case "$out" in *'merge: FAIL git merge: fatal: refusing to merge unrelated histories'*) ;; *) echo "FAIL: git's merge error not shown: $out" >&2; exit 1 ;; esac
stubs="$scratch/bin"
calls="$scratch/calls"
mkdir -p "$stubs"
cat >"$stubs/mise" <<'EOS'
#!/bin/sh
case "$1" in
  trust) exit 0 ;;
  run) [ -z "${STUB_SITE_LOG:-}" ] || echo "$2" >>"$STUB_SITE_LOG"; exit 0 ;;
  tasks) echo '{"run":["semgrep --error --baseline-commit \"$(git merge-base HEAD origin/main)\"\n"]}'; exit 0 ;;
  exec)
    shift
    [ "$1" = -- ] && shift
    case "$*" in *verdicts.mjs*) [ -z "${STUB_STALE:-}" ] || exit 1; exit 0 ;; esac
    case "$*" in *changed-modules.sh*) exit 0 ;; esac
    exec "$@" ;;
esac
exit 1
EOS
for tool in golangci-lint vlint semgrep; do
  cat >"$stubs/$tool" <<EOS
#!/bin/sh
echo "$tool \$(pwd) \$*" >>"$calls"
case " \${STUB_ANSI:-} " in *" $tool "*) printf '\n\033[31mkit/a/a.go:1:1:\033[0m\007\t$tool found "x"\n'; exit 1 ;; esac
case " \${STUB_FAIL:-} " in *" $tool "*) printf '\nkit/a/a.go:1:1: $tool found "x"\n'; exit 1 ;; esac
EOS
done
chmod +x "$stubs"/*
g switch -qc lintable main
mkdir -p "$repo/kit/a" "$repo/lint/b" "$repo/docs"
printf 'package a\n' >"$repo/kit/a/a.go"
printf 'package b\n' >"$repo/lint/b/b.go"
g add kit lint
g commit -qm lintable
lbase=$(g rev-parse lintable)
g switch -qc gochange
printf 'package a\n\nvar X = 1\n' >"$repo/kit/a/a.go"
g commit -qam gochange
gohead=$(g rev-parse gochange)
g switch -qc docchange lintable
printf 'doc\n' >"$repo/docs/á.md"
g add docs
g commit -qm docchange
dochead=$(g rev-parse docchange)
g switch -qc sitechange lintable
mkdir -p "$repo/docs/site/scripts" "$repo/docs/site/content"
: >"$repo/docs/site/scripts/generate.inputs"
printf 'page\n' >"$repo/docs/site/content/p.md"
g add docs
g commit -qm sitechange
sitehead=$(g rev-parse sitechange)
g switch -q main
mkdir -p "$repo/tools"
printf 'tools/\n' >>"$repo/.git/info/exclude"
for tool in no-binaries no-decision-docs; do
  printf '#!/bin/sh\necho "%s $*" >>"%s"\n' "$tool" "$calls" >"$repo/tools/$tool.sh"
  chmod +x "$repo/tools/$tool.sh"
done
gate() { : >"$calls"; (cd "$repo" && PATH="$stubs:$PATH" GIT_CONFIG_GLOBAL=/dev/null "$script" "$@" 2>&1); }
out=$(gate --head "$gohead" --base "$lbase") || { echo "FAIL: a clean Go change failed the partial gate: $out" >&2; exit 1; }
report=$(cat "$repo/.git/merge-check/$gohead.json")
for want in '"golangci: ok"' '"vlint: ok (1 packages)"' '"semgrep: ok"'; do
  case "$report" in *"$want"*) ;; *) echo "FAIL: report lacks $want: $report" >&2; exit 1 ;; esac
done
grep -qx "golangci-lint .*/kit run --allow-parallel-runners -c ../.config/lint/.golangci.yml --new-from-rev $lbase ./..." "$calls" || { echo "FAIL: golangci-lint not run on kit with the repository config and --new-from-rev: $(cat "$calls")" >&2; exit 1; }
if grep -q '^golangci-lint .*/lint run' "$calls"; then echo "FAIL: golangci-lint ran on an untouched module: $(cat "$calls")" >&2; exit 1; fi
grep -qx 'vlint .* ./kit/a' "$calls" || { echo "FAIL: vlint not scoped to the touched package: $(cat "$calls")" >&2; exit 1; }
grep -qx "semgrep .* --error --baseline-commit $lbase" "$calls" || { echo "FAIL: semgrep not run as the task with the base as baseline: $(cat "$calls")" >&2; exit 1; }
grep -qx 'no-binaries kit/a/a.go' "$calls" || { echo "FAIL: no-binaries not run on the changed files: $(cat "$calls")" >&2; exit 1; }
grep -qx 'no-decision-docs ' "$calls" || { echo "FAIL: no-decision-docs not run: $(cat "$calls")" >&2; exit 1; }
for tool in golangci-lint vlint semgrep; do
  out=$(STUB_FAIL=$tool gate --head "$gohead" --base "$lbase") && { echo "FAIL: a $tool finding passed the partial gate" >&2; exit 1; }
  report=$(cat "$repo/.git/merge-check/$gohead.json")
  case "$report" in *'"ok":false'*"${tool%-lint}: FAIL"*"kit/a/a.go:1:1: $tool found \\\"x\\\""*) ;; *) echo "FAIL: the $tool finding is not in the report: $report" >&2; exit 1 ;; esac
  jq -e . "$repo/.git/merge-check/$gohead.json" >/dev/null || { echo "FAIL: the report is not JSON: $report" >&2; exit 1; }
  case "$report" in *'"semgrep: '*) ;; *) echo "FAIL: semgrep skipped after a $tool finding: $report" >&2; exit 1 ;; esac
done
gate --head "$dochead" --base "$lbase" >/dev/null || { echo "FAIL: a docs change failed the partial gate" >&2; exit 1; }
out=$(STUB_STALE=1 gate --head "$dochead" --base "$lbase") && { echo "FAIL: a stale report passed the partial gate" >&2; exit 1; }
printf '%s\n' "$out" | grep -q 'reports: FAIL' || { echo "FAIL: the stale report was not named: $out" >&2; exit 1; }
out=$(STUB_STALE=1 gate --head "$dochead" --base "$lbase" --base-ref train/1-x) || { echo "FAIL: a train rider failed on the report its train rebuilds: $out" >&2; exit 1; }
grep -q 'reports: skipped' "$repo/.git/merge-check/$dochead.json" || { echo "FAIL: the rider skip was not recorded" >&2; exit 1; }
if grep -Eq '^(golangci-lint|vlint) ' "$calls"; then echo "FAIL: Go linters ran on a change without Go: $(cat "$calls")" >&2; exit 1; fi
grep -q '^semgrep ' "$calls" || { echo "FAIL: semgrep skipped on a change without Go" >&2; exit 1; }
grep -qx 'no-binaries docs/á.md' "$calls" || { echo "FAIL: no-binaries not run on a non-ASCII path as git stores it: $(cat "$calls")" >&2; exit 1; }
out=$(STUB_ANSI=golangci-lint gate --head "$gohead" --base "$lbase") && { echo "FAIL: a coloured golangci-lint finding passed the partial gate" >&2; exit 1; }
jq -e . "$repo/.git/merge-check/$gohead.json" >/dev/null || { echo "FAIL: a finding with control bytes made the report invalid JSON: $(cat "$repo/.git/merge-check/$gohead.json")" >&2; exit 1; }
if LC_ALL=C grep -q '[^[:print:]]' "$repo/.git/merge-check/$gohead.json"; then echo "FAIL: the report keeps a control byte: $(cat "$repo/.git/merge-check/$gohead.json")" >&2; exit 1; fi
nojq="$scratch/nojq"
mkdir -p "$nojq"
for dir in /usr/bin /bin; do
  for f in "$dir"/*; do
    [ -f "$f" ] && [ -x "$f" ] && [ "${f##*/}" != jq ] && ln -sf "$f" "$nojq/${f##*/}"
  done
done
: >"$calls"
out=$(cd "$repo" && PATH="$stubs:$nojq" GIT_CONFIG_GLOBAL=/dev/null "$script" --head "$gohead" --base "$lbase" 2>&1) && { echo "FAIL: a missing jq passed the partial gate: $out" >&2; exit 1; }
case "$out" in *'semgrep: FAIL jq is not installed'*) ;; *) echo "FAIL: a missing jq not reported as such: $out" >&2; exit 1 ;; esac
case "$out" in *'no semgrep task'*) echo "FAIL: a missing jq reported as a missing semgrep task: $out" >&2; exit 1 ;; esac
g switch -q lintable
for m in bench fmt parser test; do
  mkdir -p "$repo/$m/a"
  printf 'package a\n' >"$repo/$m/a/a.go"
done
mkdir -p "$repo/.config/lint"
printf 'version: "2"\n' >"$repo/.config/lint/.golangci.yml"
printf 'module example.com/kit\n' >"$repo/kit/go.mod"
g add -A
g commit -qm modules
mbase=$(g rev-parse HEAD)
g switch -qc lintcfg
printf 'version: "2"\nlinters: {}\n' >"$repo/.config/lint/.golangci.yml"
g commit -qam lintcfg
cfghead=$(g rev-parse lintcfg)
g switch -q main
g switch -qc gomod "$mbase"
printf 'module example.com/kit\n\ngo 1.22\n' >"$repo/kit/go.mod"
g commit -qam gomod
modhead=$(g rev-parse gomod)
g switch -q main
for head in "$cfghead" "$modhead"; do
  out=$(gate --head "$head" --base "$mbase") || { echo "FAIL: a lint-config change failed the partial gate: $out" >&2; exit 1; }
  for m in kit lint; do
    grep -qx "golangci-lint .*/$m run --allow-parallel-runners -c ../.config/lint/.golangci.yml ./..." "$calls" || { echo "FAIL: golangci-lint not run on $m without --new-from-rev after a lint-config change: $(cat "$calls")" >&2; exit 1; }
  done
  if grep -q '^golangci-lint .*--new-from-rev' "$calls"; then echo "FAIL: a lint-config change ran golangci-lint on new code only: $(cat "$calls")" >&2; exit 1; fi
  grep -qx 'vlint .* ./kit/\.\.\. ./lint/\.\.\..*' "$calls" || { echo "FAIL: vlint not given every module after a lint-config change: $(cat "$calls")" >&2; exit 1; }
done
gate --full --head "$gohead" --base "$lbase" >/dev/null || { echo "FAIL: --full failed with a passing check:gate" >&2; exit 1; }
[ ! -s "$calls" ] || { echo "FAIL: --full ran the partial linters: $(cat "$calls")" >&2; exit 1; }
mkdir -p "$repo/docs/site/scripts"
: >"$repo/docs/site/scripts/generate.inputs"
: >"$scratch/site-runs"
STUB_SITE_LOG="$scratch/site-runs" gate --head "$sitehead" --base "$lbase" >/dev/null || { echo "FAIL: a site change failed the partial gate" >&2; exit 1; }
grep -q site:check:fast "$scratch/site-runs" || { echo "FAIL: a site change into main skipped the generated pages check" >&2; exit 1; }
: >"$scratch/site-runs"
STUB_SITE_LOG="$scratch/site-runs" gate --head "$sitehead" --base "$lbase" --base-ref train/1-x >/dev/null || { echo "FAIL: a site change failed as a train rider" >&2; exit 1; }
grep -q site:check:fast "$scratch/site-runs" && { echo "FAIL: a train rider ran the generated pages check its train reruns" >&2; exit 1; }
grep -q site:check:rest "$scratch/site-runs" || { echo "FAIL: a train rider skipped the site build" >&2; exit 1; }
grep -q 'site:generated: skipped' "$repo/.git/merge-check/$sitehead.json" || { echo "FAIL: the rider site skip was not recorded" >&2; exit 1; }
g switch -qc noticechg "$lbase"
printf 'x\n' >"$repo/NOTICE"
g add NOTICE
g commit -qm notice
noticehead=$(g rev-parse noticechg)
g switch -q main
: >"$scratch/site-runs"
STUB_SITE_LOG="$scratch/site-runs" gate --head "$noticehead" --base "$lbase" >/dev/null || { echo "FAIL: a NOTICE change failed the partial gate" >&2; exit 1; }
grep -qx licence "$scratch/site-runs" || { echo "FAIL: a NOTICE change skipped the licence gate" >&2; exit 1; }
: >"$scratch/site-runs"
STUB_SITE_LOG="$scratch/site-runs" gate --head "$sitehead" --base "$lbase" >/dev/null || { echo "FAIL: a site change failed the partial gate" >&2; exit 1; }
grep -qx licence "$scratch/site-runs" && { echo "FAIL: a change that touches no licence input ran the licence gate" >&2; exit 1; }
echo ok
