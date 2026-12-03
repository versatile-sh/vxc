#!/usr/bin/env bash
set -euo pipefail
args=(lint -format github)
[[ ${VXC_CACHE:-false} != true ]] || args+=(-cache-dir "${VXC_CACHE_DIR:?}")
if [[ ${VXC_ONLY_NEW:-false} == true ]]; then
  case ${VXC_EVENT:-} in
    pull_request | pull_request_target)
      patch=${RUNNER_TEMP:?}/vxc-pull-request.patch
      gh api -H "Accept: application/vnd.github.v3.diff" "repos/${GITHUB_REPOSITORY:?}/pulls/${VXC_PR:?}" >"$patch.full"
      prefix=$(git rev-parse --show-prefix)
      if [[ -n $prefix ]]; then
        awk -v p="$prefix" '/^\+\+\+ / { if (substr($0, 1, 6 + length(p)) == "+++ b/" p) $0 = "+++ b/" substr($0, 7 + length(p)); else $0 = "+++ /dev/null" } { print }' "$patch.full" >"$patch"
      else
        mv "$patch.full" "$patch"
      fi
      args+=(-new-from-patch "$patch")
      ;;
    push)
      before=${VXC_BEFORE:-}
      if [[ -n $before && ! $before =~ ^0+$ ]]; then
        if git cat-file -e "$before^{commit}" 2>/dev/null || git fetch -q --no-tags --depth=1 origin "$before" 2>/dev/null; then
          args+=(-new-from-rev "$before")
        else
          echo "::notice title=vxc::only-new-issues: the previous commit of the push cannot be fetched (a force push?), so every finding is reported"
        fi
      else
        echo "::notice title=vxc::only-new-issues: the push has no previous commit, so every finding is reported"
      fi
      ;;
    *) echo "::notice title=vxc::only-new-issues applies to pull_request and push events; every finding is reported on ${VXC_EVENT:-this event}" ;;
  esac
fi
read -r -a extra <<<"${VXC_ARGS:-}"
exec vxc "${args[@]}" ${extra[@]+"${extra[@]}"}
