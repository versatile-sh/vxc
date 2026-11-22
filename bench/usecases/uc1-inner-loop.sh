#!/bin/bash
set -euo pipefail
source "$(dirname "$0")/env.sh"
W=$U/work/kubernetes
BASE=43cbb94ee84
git -C "$W" checkout -q --detach "$BASE"
export GOCACHE=$U/cache/kube-go GOLANGCI_LINT_CACHE=$U/cache/kube-gl
[ -x "$U/bin/goimports" ] || GOBIN=$U/bin go install golang.org/x/tools/cmd/goimports@v0.53.0
for spec in ${UC1_CASES:-1:112c4b98a8b 10:5ea8f9b0cf0}; do
  n=${spec%%:*} pr=${spec#*:}
  mapfile -t files < <(git -C "$W" diff --name-only "$pr^1" "$pr" -- '*.go' ':!staging' ':!vendor')
  mapfile -t dirs < <(cover "${files[@]}")
  label=uc1-kubernetes-$n-file
  (cd "$W" && flock "$LOCK" "$HERE/parity.sh" "$label" "${dirs[@]}") | tee "$U/out/$label.parity"
  findings=$(grep -oE 'findings [0-9]+' "$U/out/$label.parity" | cut -d' ' -f2)
  (cd "$HERE" && flock "$LOCK" "$VXBENCH" compare -runs "${UC1_RUNS:-20}" -warmup 1 -dir "$W" -corpus kubernetes -rules "$RULES" -findings "$findings" -mode warm \
    -reset-a "$HERE/edit.sh ${files[*]}" -reset-b "$HERE/edit.sh ${files[*]}" \
    -a "$(gldirs "${dirs[@]}")" -b "$(vxdirs "${dirs[@]}")" -out "$U/out/$label.tsv" \
    -history "$HIST" -session "$SESSION" -note "uc1 inner loop, $n-file edit (files of PR merge $pr, dirs ${dirs[*]}), every run after a fresh edit, build and result caches warm, load $(load)") | tee "$U/out/$label.txt"
  git -C "$W" checkout -q -- "${files[@]}"
  pkgs=$(printf './%s ' $(printf '%s\n' "${files[@]}" | xargs -n1 dirname | sort -u))
  printf '{"name":"%s-incumbent","dir":"%s","cpus":"0-3","nice":19,"memory_max":"8G","warmup":0,"runs":1,"commands":[
{"name":"gofmt-l","tier":"tool","cold_runs":%s,"reset_cmd":["%s/edit.sh",%s],"argv":["gofmt","-l",%s]},
{"name":"goimports-l","tier":"tool","cold_runs":%s,"reset_cmd":["%s/edit.sh",%s],"argv":["%s/bin/goimports","-l",%s]},
{"name":"go-test","tier":"tool","ok_exit":[0,1],"cold_runs":%s,"reset_cmd":["%s/edit.sh",%s],"argv":["go","test",%s]}]}\n' \
    "$label" "$W" "${UC1_RUNS:-20}" "$HERE" "$(printf '"%s",' "${files[@]}" | sed 's/,$//')" "$(printf '"%s",' "${files[@]}" | sed 's/,$//')" \
    "${UC1_RUNS:-20}" "$HERE" "$(printf '"%s",' "${files[@]}" | sed 's/,$//')" "$U" "$(printf '"%s",' "${files[@]}" | sed 's/,$//')" \
    "${UC1_TEST_RUNS:-3}" "$HERE" "$(printf '"%s",' "${files[@]}" | sed 's/,$//')" "$(printf '"%s",' $pkgs | sed 's/,$//')" > "$U/out/$label-incumbent.json"
  mkdir -p "$U/out/$label-incumbent"
  (cd "$HERE" && flock "$LOCK" "$VXBENCH" run -out "$U/out/$label-incumbent" "$U/out/$label-incumbent.json") > "$U/out/$label-incumbent.tsv" 2> "$U/out/$label-incumbent.err" || true
  git -C "$W" checkout -q -- "${files[@]}"
done
