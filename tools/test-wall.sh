#!/usr/bin/env bash
set -euo pipefail
timeout_min=${1:-30}
share=${2:-50}
limit=$((timeout_min * 60 * share / 100))
over=$(jq -rs --argjson limit "$limit" '
  [.[] | select(.Test == null and .Elapsed != null and (.Action == "pass" or .Action == "fail")) | {package: .Package, wall: .Elapsed}]
  | map(select(.wall > $limit)) | .[] | "\(.package) \(.wall)"' || true)
if [ -n "$over" ]; then
  while read -r pkg wall; do
    echo "test-wall: $pkg took ${wall}s, over ${share}% of the ${timeout_min}m test timeout (${limit}s); split its slow tests into sibling packages (runMu serialises typed-host runs inside one test binary)" >&2
  done <<<"$over"
  exit 1
fi
