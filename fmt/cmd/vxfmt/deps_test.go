package main

import (
	"os/exec"
	"strings"
	"testing"
)

// TestBinaryStaysFreeOfNetworkStack keeps net, net/http, crypto/tls and zap out of the vxfmt link (#435): they force
// the cgo resolver in and slow every one-file run.
func TestBinaryStaysFreeOfNetworkStack(t *testing.T) {
	out, err := exec.CommandContext(t.Context(), "go", "list", "-deps", ".").Output()
	if err != nil {
		t.Fatalf("go list -deps: %v", err)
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
