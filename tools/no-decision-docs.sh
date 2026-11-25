#!/usr/bin/env bash
set -euo pipefail
cd "$(git rev-parse --show-toplevel)"
hits=$(git grep -nE '^(# ADR[ -]|## Decision$|Status: \*\*?(Accepted|Proposed|Rejected|Superseded))' -- '*.md' '*.mdx' ':!docs/rules/' ':!docs/site/content/' || true)
[ -z "$hits" ] || { echo "decision record in the product repository; move it to the project records:" >&2; echo "$hits" >&2; exit 1; }
