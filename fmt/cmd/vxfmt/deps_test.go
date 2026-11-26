package main

import (
	"os/exec"
	"strings"
	"testing"
)

// A one-file vxfmt run is bounded by process start (issue #435). net/http, crypto/tls and the zap logger each pull the
// cgo resolver in, which makes the binary dynamically linked and adds about 10 percent CPU to every run; they came in
// through the logger of gci. This pins them out of the link.
func TestBinaryStaysFreeOfNetworkStack(t *testing.T) {
	out, err := exec.CommandContext(t.Context(), "go", "list", "-deps", ".").Output()
	if err != nil {
		t.Skipf("go list unavailable: %v", err)
	}
	have := map[string]bool{}
	for _, p := range strings.Fields(string(out)) {
		have[p] = true
	}
	for _, banned := range []string{"net", "net/http", "crypto/tls", "go.uber.org/zap"} {
		if have[banned] {
			t.Errorf("vxfmt links %s; a dependency imports it again (see issue #435)", banned)
		}
	}
}
