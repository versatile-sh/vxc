#!/usr/bin/env bash
set -euo pipefail
guard=$(cd "$(dirname "$0")" && pwd)/no-network.sh
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
mkdir -p "$tmp/cmd/app" "$tmp/quiet" "$tmp/dial"
printf 'module example.com/m\n\ngo 1.22\n' >"$tmp/go.mod"
printf 'package quiet\n\nfunc Name() string { return "q" }\n' >"$tmp/quiet/quiet.go"
printf 'package dial\n\nimport "net/http"\n\nfunc Get(u string) error { _, err := http.Get(u); return err }\n' >"$tmp/dial/dial.go"
printf 'package main\n\nimport "example.com/m/quiet"\n\nfunc main() { println(quiet.Name()) }\n' >"$tmp/cmd/app/main.go"
: >"$tmp/allow.txt"
run() { NO_NETWORK_ROOT=$tmp NO_NETWORK_ALLOW=$tmp/allow.txt NO_NETWORK_TARGETS=./cmd/app GOWORK=off GOFLAGS=-mod=mod "$guard"; }
run >/dev/null || { echo "FAIL: a binary with no network import was refused" >&2; exit 1; }
printf 'package main\n\nimport (\n\t"example.com/m/dial"\n\t"example.com/m/quiet"\n)\n\nfunc main() { println(quiet.Name(), dial.Get("") == nil) }\n' >"$tmp/cmd/app/main.go"
if run 2>/dev/null; then echo "FAIL: an unlisted package importing net/http was accepted" >&2; exit 1; fi
printf 'example.com/m/dial  test client\n' >"$tmp/allow.txt"
run >/dev/null || { echo "FAIL: a listed package was refused" >&2; exit 1; }
printf 'package main\n\nimport "example.com/m/quiet"\n\nfunc main() { println(quiet.Name()) }\n' >"$tmp/cmd/app/main.go"
if run 2>/dev/null; then echo "FAIL: a stale allow-list entry was accepted" >&2; exit 1; fi
echo ok
