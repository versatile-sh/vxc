package host_test

import "testing"

func TestRecvcheck(t *testing.T) {
	runHosted(t, "recvcheck", "recvcheck/a", map[string]any{})
	runHosted(t, "recvcheck", "recvcheck/b", map[string]any{})
}
