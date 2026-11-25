#!/bin/bash
set -euo pipefail
golangci-lint --version | grep -q "version 2.15.0 " || { echo "golangci-lint 2.15.0 required" >&2; exit 1; }
here=$(cd "$(dirname "$0")" && pwd)
only=${1:-}
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
for dir in "$here"/*/; do
  name=$(basename "$dir")
  if [ -n "$only" ] && [ "$only" != "$name" ]; then continue; fi
  run="$work/$name"
  mkdir -p "$run"
  cp -a "$dir/." "$run/"
  find "$run" -name '*.go.txt' | while read -r f; do mv "$f" "${f%.txt}"; done
  rm -f "$run"/stdout.golden "$run"/stderr.golden "$run"/exit.golden "$run"/edits.golden
  code=0
  (cd "$run" && GOWORK=off golangci-lint run -c .golangci.yml --path-mode=abs --output.json.path "$work/$name.json" ./... >"$work/$name.out" 2>"$work/$name.err") || code=$?
  sed "s|$run/||g" "$work/$name.out" >"$dir/stdout.golden"
  rm -f "$dir/stderr.golden" "$dir/edits.golden"
  if [ -s "$work/$name.err" ]; then sed "s|$run/||g" "$work/$name.err" >"$dir/stderr.golden"; fi
  echo "$code" >"$dir/exit.golden"
  if [ "$code" = 1 ] && [ -s "$work/$name.json" ]; then
    jq -r --arg run "$run/" '.Issues[]? | select(.FromLinter=="nolintlint") | . as $i | ($i.SuggestedFixes // [])[] | .TextEdits[] | "\($i.Pos.Filename | ltrimstr($run)):\($i.Pos.Line):\($i.Pos.Column) [\(.Pos),\(.End)) \((.NewText // "") | if . == "" then "\"\"" else ("\"" + @base64d + "\"") end)"' "$work/$name.json" >"$work/$name.edits" || true
    if [ -s "$work/$name.edits" ]; then mv "$work/$name.edits" "$dir/edits.golden"; fi
  fi
done
