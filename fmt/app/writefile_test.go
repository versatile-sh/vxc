package app

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var errDisk = errors.New("file too large")

type shortDisk struct {
	*os.File
	room       int
	failRepair bool
}

func (s *shortDisk) Write(b []byte) (int, error) {
	if len(b) > s.room {
		n, _ := s.File.Write(b[:s.room])
		return n, errDisk
	}
	return s.File.Write(b)
}

func (s *shortDisk) WriteAt(b []byte, off int64) (int, error) {
	if s.failRepair {
		return 0, errDisk
	}
	return s.File.WriteAt(b, off)
}

func seamDisk(t *testing.T, room int, failRepair bool) {
	t.Helper()
	prev := openOut
	openOut = func(name string, perm fs.FileMode) (outFile, error) {
		f, err := os.OpenFile(name, os.O_WRONLY, perm)
		if err != nil {
			return nil, err
		}
		return &shortDisk{File: f, room: room, failRepair: failRepair}, nil
	}
	t.Cleanup(func() { openOut = prev })
}

func leftovers(t *testing.T, dir string) []string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, e := range entries {
		names = append(names, e.Name())
	}
	return names
}

func TestWriteFileRestoresTheOriginalAfterAPartialWrite(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "a.go")
	orig := []byte("package p\nfunc  A() {}\n")
	if err := os.WriteFile(path, orig, 0o644); err != nil {
		t.Fatal(err)
	}
	seamDisk(t, 5, false)
	var errOut bytes.Buffer
	if err := writeFile(path, orig, []byte("package p\n\nfunc A() {}\n"), 0o644, &errOut); !errors.Is(err, errDisk) {
		t.Fatalf("err = %v", err)
	}
	got, _ := os.ReadFile(path)
	if !bytes.Equal(got, orig) {
		t.Fatalf("not restored: %q", got)
	}
	if names := leftovers(t, dir); len(names) != 1 || errOut.Len() != 0 {
		t.Fatalf("leftovers %v, stderr %q", names, errOut.String())
	}
}

func TestWriteFileKeepsTheBackupWhenTheRestoreFails(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "a.go")
	orig := []byte("package p\nfunc  A() {}\n")
	if err := os.WriteFile(path, orig, 0o644); err != nil {
		t.Fatal(err)
	}
	seamDisk(t, 5, true)
	var errOut bytes.Buffer
	if err := writeFile(path, orig, []byte("package p\n\nfunc A() {}\n"), 0o644, &errOut); !errors.Is(err, errDisk) {
		t.Fatalf("err = %v", err)
	}
	names := leftovers(t, dir)
	if len(names) != 2 {
		t.Fatalf("want the file and its backup, got %v", names)
	}
	var bak string
	for _, n := range names {
		if n != "a.go" {
			bak = n
		}
	}
	data, _ := os.ReadFile(filepath.Join(dir, bak))
	if !bytes.Equal(data, orig) || !strings.HasPrefix(bak, "a.go.") {
		t.Fatalf("backup %q holds %q", bak, data)
	}
	want := "gofmt: " + path + ": error restoring file to original: " + errDisk.Error() + "; backup in " + filepath.Join(dir, bak) + "\n"
	if errOut.String() != want {
		t.Fatalf("stderr %q, want %q", errOut.String(), want)
	}
}

func TestWriteFileDropsTheBackupWhenNothingWasWritten(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "a.go")
	orig := []byte("package p\nfunc  A() {}\n")
	if err := os.WriteFile(path, orig, 0o644); err != nil {
		t.Fatal(err)
	}
	seamDisk(t, 0, false)
	if err := writeFile(path, orig, []byte("package p\n"), 0o644, &bytes.Buffer{}); !errors.Is(err, errDisk) {
		t.Fatalf("err = %v", err)
	}
	if names := leftovers(t, dir); len(names) != 1 {
		t.Fatalf("leftovers %v", names)
	}
}
