//go:build unix

package relink

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPatchOfABrokenStateNeedsTheFullLink(t *testing.T) {
	dir := t.TempDir()
	write := func(name string, b []byte) string {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, b, 0o600); err != nil {
			t.Fatal(err)
		}
		return p
	}
	base := write("base", []byte("x"))
	for name, content := range map[string][]byte{
		"empty":   nil,
		"short":   []byte("vxstate2"),
		"foreign": make([]byte, 8192),
		"torn":    append([]byte("vxstate2\xff\xff\xff\xff\xff\xff\xff\x7f"), make([]byte, 8192)...),
	} {
		t.Run(name, func(t *testing.T) {
			out := filepath.Join(dir, name+".out")
			_, err := Patch(Request{State: write(name, content), Base: base, Output: out})
			if err == nil || !strings.HasPrefix(err.Error(), "full link needed: ") {
				t.Fatalf("got %v", err)
			}
			if _, err := os.Stat(out); err == nil {
				t.Fatal("output left behind")
			}
		})
	}
}
