package relink

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestChangingRelinkBumpsItsVersion(t *testing.T) {
	const record = "testdata/version"
	names, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	h := sha256.New()
	for _, n := range names {
		if strings.HasSuffix(n, "_test.go") || n == "version.go" {
			continue
		}
		b, err := os.ReadFile(n)
		if err != nil {
			t.Fatal(err)
		}
		fmt.Fprintf(h, "%s\x00%s\x00", n, strings.ReplaceAll(string(b), "\r\n", "\n"))
	}
	now := Version + " " + hex.EncodeToString(h.Sum(nil)) + "\n"
	raw, err := os.ReadFile(record)
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	if string(raw) == now {
		return
	}
	recorded, _, _ := strings.Cut(string(raw), " ")
	mode := os.Getenv("RELINK_VERSION_RECORD")
	if mode == "" || recorded == Version && mode != "unchanged" {
		t.Fatalf("test/relink changed since version %q: bump Version when a byte of a patched binary can change, then record it with RELINK_VERSION_RECORD=1 (RELINK_VERSION_RECORD=unchanged when none can)", recorded)
	}
	if err := os.MkdirAll(filepath.Dir(record), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(record, []byte(now), 0o600); err != nil {
		t.Fatal(err)
	}
}
