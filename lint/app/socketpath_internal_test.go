package app

import (
	"path/filepath"
	"strings"
	"testing"
)

const unixSunPathLimit = 107

func TestSocketPathFitsTheUnixLimitWhenTempDirIsLong(t *testing.T) {
	long := filepath.Join(t.TempDir(), strings.Repeat("t", 90))
	t.Setenv("XDG_CACHE_HOME", long)
	t.Setenv("TMPDIR", long)
	sock, err := socketPath()
	if err != nil {
		t.Fatal(err)
	}
	if len(sock) > unixSunPathLimit {
		t.Fatalf("socket path is %d bytes, over the %d-byte unix limit: %s", len(sock), unixSunPathLimit, sock)
	}
}
