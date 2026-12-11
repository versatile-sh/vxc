#!/usr/bin/env bash
set -euo pipefail
ref=${VXTEST_ACTION_REF:-}
bin=${RUNNER_TEMP:?}/vxtest-bin
mkdir -p "$bin"
if [[ $ref =~ ^v[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z.-]+)?$ ]]; then
  GOBIN=$bin go install "github.com/versatile-sh/vxc/test/cmd/vxtest@$ref"
else
  (cd "$GITHUB_ACTION_PATH/.." && GOWORK=off go build -o "$bin/vxtest" ./cmd/vxtest)
fi
echo "$bin" >>"${GITHUB_PATH:?}"
"$bin/vxtest" -version
