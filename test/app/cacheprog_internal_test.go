package app

import (
	"strings"
	"testing"
)

func TestTestBinariesGetTheRemoteBuildCache(t *testing.T) {
	cases := []struct {
		name   string
		remote string
		want   bool
	}{
		{"with a remote", "http://127.0.0.1:1/cache", true},
		{"without a remote", "", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			o := options{remote: c.remote, cache: t.TempDir()}
			got := false
			for _, kv := range o.testEnv(1) {
				got = got || strings.HasPrefix(kv, "GOCACHEPROG=") && strings.HasSuffix(kv, " -remote "+c.remote)
			}
			if got != c.want {
				t.Fatalf("GOCACHEPROG in the test environment = %v, want %v", got, c.want)
			}
		})
	}
}
