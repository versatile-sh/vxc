package format_test

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/versatile-sh/vxc/fmt/format"
)

func TestReadFileMatchesOS(t *testing.T) {
	dir := t.TempDir()
	var c format.Checker
	for i, n := range []int{0, 1, 511, 512, 513, 4096, 1<<20 - 1, 1 << 20, 3 << 20} {
		path := filepath.Join(dir, "f"+string(rune('a'+i)))
		want := bytes.Repeat([]byte("x"), n)
		if err := os.WriteFile(path, want, 0o600); err != nil {
			t.Fatal(err)
		}
		for _, size := range []int64{int64(n), 0, int64(n) / 2} {
			got, err := c.ReadFile(path, size)
			if err != nil || !bytes.Equal(got, want) {
				t.Fatalf("size %d hint %d: got %d bytes, err %v", n, size, len(got), err)
			}
		}
	}
	if _, err := c.ReadFile(filepath.Join(dir, "missing"), 1); err == nil {
		t.Fatal("a missing file read without error")
	}
}
