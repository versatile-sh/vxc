#!/usr/bin/env bash
set -euo pipefail
read -r -a packages <<<"${VXTEST_PACKAGES:-}"
read -r -a extra <<<"${VXTEST_ARGS:-}"
select=(-all)
if [[ ${VXTEST_EVENT:-} == pull_request ]]; then
  [[ -n ${VXTEST_BASE:-} ]] || { echo "::error title=vxtest::the pull request has no base commit" >&2; exit 2; }
  select=(-base "$VXTEST_BASE")
fi
shard=()
if [[ -n ${VXTEST_SHARD:-} || -n ${VXTEST_SHARDS:-} ]]; then
  [[ -n ${VXTEST_SHARD:-} && -n ${VXTEST_SHARDS:-} ]] || { echo "::error title=vxtest::shard and shards go together: set both" >&2; exit 2; }
  shard=(-shard "$VXTEST_SHARD/$VXTEST_SHARDS")
fi
remote=()
[[ -z ${VXTEST_REMOTE:-} ]] || remote=(-remote "$VXTEST_REMOTE")
junit=${RUNNER_TEMP:?}/vxtest-junit.xml
echo "junit=$junit" >>"$GITHUB_OUTPUT"
{
  echo "### vxtest selection"
  echo '```'
  vxtest "${select[@]}" ${shard[@]+"${shard[@]}"} ${remote[@]+"${remote[@]}"} -dry-run -explain ${packages[@]+"${packages[@]}"} ${extra[@]+"${extra[@]}"}
  echo '```'
} >>"$GITHUB_STEP_SUMMARY"
vxtest "${select[@]}" ${shard[@]+"${shard[@]}"} ${remote[@]+"${remote[@]}"} -split "${VXTEST_SPLIT:-0}" -junit "$junit" ${packages[@]+"${packages[@]}"} ${extra[@]+"${extra[@]}"}
