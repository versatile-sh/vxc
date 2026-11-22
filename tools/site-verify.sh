#!/bin/sh
set -eu
cd "$(git rev-parse --show-toplevel)"
head=$(git rev-parse HEAD)
if [ -n "$(git status --porcelain -- docs/site)" ]; then
  echo "site:verify: docs/site has uncommitted changes; commit them first, the report belongs to HEAD" >&2
  exit 1
fi
command -v agent-browser >/dev/null || { echo "site:verify: agent-browser is not installed (npm i -g agent-browser && agent-browser install)" >&2; exit 1; }
common=$(cd "$(git rev-parse --git-common-dir)" && pwd)
out="$common/site-verify/$head"
rm -rf "$out"; mkdir -p "$out"
port=${SITE_VERIFY_PORT:-3917}
url="http://localhost:$port"
session="site-verify-$$"

(cd docs/site && bun install --frozen-lockfile --silent && bun run build) >"$out/build.log" 2>&1 || { echo "site:verify: build failed, see $out/build.log" >&2; exit 1; }
(cd docs/site && PORT=$port exec bun src/main.ts) >"$out/server.log" 2>&1 &
server=$!
trap 'agent-browser --session "$session" close >/dev/null 2>&1 || true; kill "$server" 2>/dev/null || true' EXIT INT TERM
i=0; until curl -fs "$url/up" >/dev/null 2>&1; do i=$((i + 1)); [ $i -lt 50 ] || { echo "site:verify: the preview did not start on $url" >&2; exit 1; }; sleep 0.2; done

ab() { agent-browser --session "$session" "$@"; }
checks=""; failed=0
record() { d=$(printf '%s' "$3" | tr -d '"\\'); checks="$checks${checks:+,}{\"name\":\"$1\",\"ok\":$2,\"detail\":\"$d\"}"; [ "$2" = true ] || { failed=1; echo "site:verify: FAIL $1: $3" >&2; }; }

for page in ${SITE_VERIFY_PAGES:-/ /docs/guide}; do
  for width in 375 1440; do
    for scheme in light dark; do
      name="$(printf '%s' "$page" | tr -c 'a-z0-9\n' '-' | sed 's/^-*$/home/;s/^-//')-$width-$scheme"
      ab set viewport "$width" 900 >/dev/null
      ab set media "$scheme" >/dev/null
      ab errors --clear >/dev/null; ab console --clear >/dev/null
      ab open "$url$page" >/dev/null
      ab wait 1500 >/dev/null
      ab screenshot "$out/$name.png" >/dev/null
      ab eval "window.scrollTo(0, document.scrollingElement.scrollHeight)" >/dev/null; ab scroll down 1000 >/dev/null
      ab wait 800 >/dev/null
      scroll=$(ab eval '(() => { const e = document.scrollingElement, max = e.scrollHeight - innerHeight; return max <= 2 || scrollY >= max - 2 ? "ok" : `stuck at ${Math.round(scrollY)} of ${max}`; })()' | tr -d '"')
      [ "$scroll" = ok ] && record "$name scroll" true "reached the bottom" || record "$name scroll" false "$scroll"
      tabs=$(ab eval '(async () => { const bad = []; for (const list of document.querySelectorAll("[role=tablist]")) { const tabs = [...list.querySelectorAll("[role=tab]")]; for (const t of tabs.slice(0, 4)) { t.click(); await new Promise((r) => setTimeout(r, 150)); if (t.getAttribute("aria-selected") !== "true") bad.push(t.textContent.trim().slice(0, 20)); } } return bad.length ? "not selected: " + bad.join("|") : "ok"; })()' | tr -d '"')
      [ "$tabs" = ok ] && record "$name tabs" true "every tab clicked is selected" || record "$name tabs" false "$tabs"
      errors=$(ab --json errors | bun -e 'const j = JSON.parse(await Bun.stdin.text()); console.log(j.data.errors.length)')
      console=$(ab --json console | bun -e 'const j = JSON.parse(await Bun.stdin.text()); console.log(j.data.messages.filter((m) => m.type === "error").length)')
      [ "$errors$console" = 00 ] && record "$name console" true "no errors" || record "$name console" false "$errors page errors, $console console errors"
    done
  done
done

ok=true; [ $failed = 0 ] || ok=false
printf '{"head":"%s","ok":%s,"checks":[%s]}\n' "$head" "$ok" "$checks" >"$out/report.json"
echo "site:verify: $([ $ok = true ] && echo passed || echo FAILED), report $out/report.json"
[ $ok = true ]
