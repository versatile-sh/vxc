package resultcache

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestSameContentAgreesWithTheContentKey(t *testing.T) {
	size := 5*compareBlock + 17
	base := bytes.Repeat([]byte("0123456789abcdef"), size/16+1)[:size]
	dir := t.TempDir()
	file := func(name string, change func(b []byte) []byte) *os.File {
		t.Helper()
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, change(bytes.Clone(base)), 0o600); err != nil {
			t.Fatal(err)
		}
		f, err := os.Open(p)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { f.Close() })
		return f
	}
	flip := func(at int) func(b []byte) []byte {
		return func(b []byte) []byte { b[at] ^= 1; return b }
	}
	one := file("one", func(b []byte) []byte { return b })
	for name, c := range map[string]struct {
		change func(b []byte) []byte
		at     int64
	}{
		"equal":         {func(b []byte) []byte { return b }, 0},
		"first byte":    {flip(0), 0},
		"in the middle": {flip(2*compareBlock + 5), 2 * compareBlock},
		"last byte":     {flip(size - 1), 5 * compareBlock},
		"one more":      {func(b []byte) []byte { return append(b, 0) }, -1},
		"one less":      {func(b []byte) []byte { return b[:len(b)-1] }, -1},
	} {
		for _, first := range []int64{0, 1, 2*compareBlock + 9, 5 * compareBlock, 1 << 40} {
			other := file("other", c.change)
			same, at, err := SameContent(one, other, first)
			if err != nil || same != (name == "equal") {
				t.Fatalf("%s, looking at %d first: same %v, %v", name, first, same, err)
			}
			if !same && c.at >= 0 && at/compareBlock != c.at/compareBlock {
				t.Fatalf("%s, looking at %d first: differs at %d, want %d", name, first, at, c.at)
			}
		}
	}
	if same, _, err := SameContent(one, one, 0); err != nil || !same {
		t.Fatalf("a file is the same as itself: %v %v", same, err)
	}
}
