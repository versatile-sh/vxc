#!/usr/bin/env bash
set -euo pipefail
guard=$(cd "$(dirname "$0")" && pwd)/test-wall.sh
event() { printf '{"Action":"%s","Package":"%s","Elapsed":%s}\n' "$1" "$2" "$3"; }
{ event pass p/a 100; event pass p/b 899.9; printf '{"Action":"pass","Package":"p/c","Test":"TestX","Elapsed":5000}\n'; } | "$guard" 30 || { echo "FAIL: packages under half the timeout refused" >&2; exit 1; }
if { event pass p/a 100; event pass p/b 901; } | "$guard" 30 2>/dev/null; then echo "FAIL: package over half the timeout accepted" >&2; exit 1; fi
if { event fail p/a 1000; } | "$guard" 30 2>/dev/null; then echo "FAIL: failing package over half the timeout accepted" >&2; exit 1; fi
if { event pass p/a 400; } | "$guard" 10 2>/dev/null; then echo "FAIL: package over half of a 10m timeout accepted" >&2; exit 1; fi
echo ok
