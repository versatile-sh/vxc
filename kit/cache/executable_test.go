package cache

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestFileSumKeepsOneIndexPerPath(t *testing.T) {
	dir := t.TempDir()
	s, err := Open(filepath.Join(dir, "c"), time.Now)
	if err != nil {
		t.Fatal(err)
	}
	a, b := filepath.Join(dir, "a"), filepath.Join(dir, "b")
	for _, p := range []string{a, b} {
		if err := os.WriteFile(p, []byte(p), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	for _, p := range []string{a, b, a, b} {
		if _, err := fileSum(s, p); err != nil {
			t.Fatal(err)
		}
	}
	idx, err := os.ReadDir(s.indexes())
	if err != nil || len(idx) != 2 {
		t.Fatalf("indexes = %d, %v; want one per path", len(idx), err)
	}
}
