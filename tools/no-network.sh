#!/usr/bin/env bash
set -euo pipefail
cd "${NO_NETWORK_ROOT:-$(git rev-parse --show-toplevel)}"
allow=${NO_NETWORK_ALLOW:-tools/network-allow.txt}
read -r -a targets <<<"${NO_NETWORK_TARGETS:-./cmd/vxc ./cmd/vxc/vxc-typed ./lint/cmd/vxlint ./fmt/cmd/vxfmt ./test/cmd/vxtest}"
net='^(net|net/http|net/http/httputil|net/rpc|net/smtp|crypto/tls)$'
found=$(for goos in linux darwin windows; do
  CGO_ENABLED=0 GOOS=$goos GOARCH=amd64 go list -deps -f '{{if not .Standard}}{{.ImportPath}}{{range .Imports}} {{.}}{{end}}{{end}}' "${targets[@]}"
done | awk -v re="$net" '{for (i = 2; i <= NF; i++) if ($i ~ re) {print $1; break}}' | sort -u)
listed=$( { grep -vE '^\s*(#|$)' "$allow" || true; } | awk '{print $1}' | sort -u)
new=$(comm -23 <(echo "$found") <(echo "$listed") | sed '/^$/d')
stale=$(comm -13 <(echo "$found") <(echo "$listed") | sed '/^$/d')
[ -z "$new" ] || { echo "a shipped package imports a network package and $allow does not list it (docs/threat-model.md must say why):" >&2; echo "$new" >&2; exit 1; }
[ -z "$stale" ] || { echo "$allow lists packages the binaries no longer link with a network import; remove them:" >&2; echo "$stale" >&2; exit 1; }
echo "no-network: $(echo "$found" | sed '/^$/d' | wc -l) packages import a network package, all listed in $allow"
