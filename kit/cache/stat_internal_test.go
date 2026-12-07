//go:build linux || darwin

package cache

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func later() time.Time { return time.Now().Add(time.Hour) }

func recordOnce(t *testing.T, s *Files, root, path string) {
	t.Helper()
	r := s.Begin(root, Hash{})
	p := r.Probe(path)
	src, err := r.ReadFile(&p)
	if err != nil {
		t.Fatal(err)
	}
	r.Read(&p, src)
	r.Get(&p)
	r.Put(&p, src)
	if err := r.Close(); err != nil {
		t.Fatal(err)
	}
}

func oldFile(t *testing.T, path, body string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	old := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
	if err := os.Chtimes(path, old, old); err != nil {
		t.Fatal(err)
	}
}

func TestARecordTakenOnAnotherDeviceIsNotKnownByItsStat(t *testing.T) {
	dir := t.TempDir()
	s, err := Open(filepath.Join(dir, "c"), later)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "f.go")
	oldFile(t, path, "package f\n")
	recordOnce(t, s, dir, path)
	r := s.Begin(dir, Hash{})
	if p := r.Probe(path); !p.Known {
		t.Fatal("an unchanged file on the same device is not known by its stat")
	}
	rec := r.old[path]
	if rec.st.dev == 0 {
		t.Fatal("the record does not hold the file's device")
	}
	rec.st.dev ^= 1
	r.old[path] = rec
	if p := r.Probe(path); p.Known {
		t.Fatal("a record with the same size, times and inode on another device is known by its stat")
	}
}

func TestAFileOnAFilesystemWithoutReliableChangeTimesIsNeverKnownByItsStat(t *testing.T) {
	dir := t.TempDir()
	s, err := Open(filepath.Join(dir, "c"), later)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "f.go")
	oldFile(t, path, "package f\n")
	st, _, err := statOf(path)
	if err != nil {
		t.Fatal(err)
	}
	tracked.Delete(st.dev)
	real := filesystemType
	filesystemType = func(string) (int64, error) { return testWeakMagic, nil }
	t.Cleanup(func() {
		filesystemType = real
		tracked.Delete(st.dev)
	})
	recordOnce(t, s, dir, path)
	r := s.Begin(dir, Hash{})
	if r.old[path].trusted {
		t.Fatal("a record on a filesystem without reliable change times is trusted")
	}
	if p := r.Probe(path); p.Known {
		t.Fatal("a file on a filesystem without reliable change times is known by its stat")
	}
}

func TestReadFileRecordsTheStatOfTheBytesItRead(t *testing.T) {
	dir := t.TempDir()
	s, err := Open(filepath.Join(dir, "c"), later)
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range []string{"a", "b"} {
		if err := os.Mkdir(filepath.Join(dir, n), 0o750); err != nil {
			t.Fatal(err)
		}
		oldFile(t, filepath.Join(dir, n, "f.go"), "package "+n+"\n")
	}
	point := func(to string) {
		t.Helper()
		_ = os.Remove(filepath.Join(dir, "src"))
		if err := os.Symlink(filepath.Join(dir, to), filepath.Join(dir, "src")); err != nil {
			t.Fatal(err)
		}
	}
	path := filepath.Join(dir, "src", "f.go")
	point("a")
	r := s.Begin(dir, Hash{})
	p := r.Probe(path)
	point("b")
	src, err := r.ReadFile(&p)
	if err != nil {
		t.Fatal(err)
	}
	r.Read(&p, src)
	r.Get(&p)
	r.Put(&p, src)
	if err := r.Close(); err != nil {
		t.Fatal(err)
	}
	point("a")
	r = s.Begin(dir, Hash{})
	if p := r.Probe(path); p.Known {
		v, _ := r.Get(&p)
		t.Fatalf("the record of b's bytes is known by a's stat and replays %q", v)
	}
}

func TestAStatKeyIdentifiesAFileOnlyOnATrustedFilesystemAfterItSettled(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "go")
	oldFile(t, path, "binary v1\n")
	key, ok := StatKey(path, later())
	if !ok {
		t.Fatal("a settled file on a trusted filesystem has no stat key")
	}
	if _, ok := StatKey(path, time.Now().Add(-time.Hour)); ok {
		t.Fatal("a file that changed after the settle time has a stat key")
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	oldFile(t, path, "binary v2\n")
	if again, ok := StatKey(path, later()); !ok || string(again) == string(key) {
		t.Fatal("a file replaced by one of the same size and modification time has the same stat key")
	}
	st, _, err := statOf(path)
	if err != nil {
		t.Fatal(err)
	}
	tracked.Delete(st.dev)
	real := filesystemType
	filesystemType = func(string) (int64, error) { return testWeakMagic, nil }
	t.Cleanup(func() {
		filesystemType = real
		tracked.Delete(st.dev)
	})
	if _, ok := StatKey(path, later()); ok {
		t.Fatal("a file on a filesystem without reliable change times has a stat key")
	}
}
