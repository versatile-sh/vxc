package cache

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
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

func TestFileSumHashesALargeFileWithoutHoldingIt(t *testing.T) {
	path := filepath.Join(t.TempDir(), "big")
	body := bytes.Repeat([]byte("0123456789abcdef"), 1<<20)
	if err := os.WriteFile(path, body, 0o600); err != nil {
		t.Fatal(err)
	}
	s := openTemp(t)
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	got, err := fileSum(s, path)
	runtime.ReadMemStats(&after)
	if err != nil || got != Sum(body) {
		t.Fatalf("%x, %v; want the sum of the whole file", got, err)
	}
	if used := after.TotalAlloc - before.TotalAlloc; used > 4<<20 {
		t.Errorf("%d bytes allocated for a file of %d", used, len(body))
	}
}
