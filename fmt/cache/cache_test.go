package cache_test

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/versatile-sh/vxc/fmt/cache"
)

func record(t *testing.T, mtime time.Time) (string, *cache.Cache, os.FileInfo) {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "a.go")
	if err := os.WriteFile(path, []byte("package a\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(path, mtime, mtime); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	c := cache.Open(filepath.Join(dir, "cache"), "ns", time.Now)
	c.Put(path, info, c.ContentKey("", []byte("package a\n")), true)
	return path, c, info
}

func TestStatDistrustsAnEntryRecordedWithinTheRacyWindow(t *testing.T) {
	mtime := time.Now()
	path, c, _ := record(t, mtime)
	if err := os.WriteFile(path, []byte("package b\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(path, mtime, mtime); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if v := c.Stat(path, info); v != cache.Unknown {
		t.Fatalf("same-size rewrite with the same mtime in the racy window: got %v, want Unknown", v)
	}
	if v := c.Content(path, info, c.ContentKey("", []byte("package b\n"))); v != cache.Unknown {
		t.Fatalf("content of the rewrite: got %v, want Unknown", v)
	}
}

func TestStatTrustsAnEntryRecordedAfterTheRacyWindow(t *testing.T) {
	path, c, info := record(t, time.Now().Add(-time.Hour))
	if v := c.Stat(path, info); v != cache.Clean {
		t.Fatalf("got %v, want Clean", v)
	}
}
