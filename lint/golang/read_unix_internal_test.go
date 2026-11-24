//go:build unix

package golang

import (
	"bytes"
	"errors"
	"go/build"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"testing"
	"time"
)

func TestReadIntoFIFO(t *testing.T) {
	path := filepath.Join(t.TempDir(), "fifo")
	if err := syscall.Mkfifo(path, 0o600); err != nil {
		t.Fatal(err)
	}
	want := []byte(strings.Repeat("fifo data\n", 1000))
	go func() {
		w, err := os.OpenFile(path, os.O_WRONLY, 0)
		if err != nil {
			return
		}
		_, _ = w.Write(want)
		_ = w.Close()
	}()
	type result struct {
		got []byte
		err error
	}
	done := make(chan result, 1)
	go func() {
		got, err := readInto(path, nil)
		done <- result{got, err}
	}()
	select {
	case r := <-done:
		if r.err != nil || !bytes.Equal(r.got, want) {
			t.Fatalf("fifo: %d bytes, %v; want %d bytes", len(r.got), r.err, len(want))
		}
	case <-time.After(10 * time.Second):
		t.Fatal("fifo read did not finish")
	}
}

func TestReadIntoSpecialFiles(t *testing.T) {
	if got, err := readInto("/dev/null", nil); err != nil || len(got) != 0 {
		t.Fatalf("/dev/null: %q, %v", got, err)
	}
	dir := t.TempDir()
	_, err := readInto(dir, nil)
	var pe *fs.PathError
	if !errors.As(err, &pe) || pe.Op != "read" || pe.Path != dir || !errors.Is(err, syscall.EISDIR) {
		t.Fatalf("directory: %v, want a read PathError wrapping EISDIR", err)
	}
	if _, want := os.ReadFile(dir); want == nil || err.Error() != want.Error() {
		t.Fatalf("directory: %v, os.ReadFile says %v", err, want)
	}
	if runtime.GOOS == "linux" {
		got, err := readInto("/proc/self/status", nil)
		if err != nil || !bytes.Contains(got, []byte("Name:")) {
			t.Fatalf("/proc/self/status: %d bytes, %v", len(got), err)
		}
	}
	target := filepath.Join(dir, "target.go")
	if err := os.WriteFile(target, []byte("package p\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "link.go")
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
	if got, err := readInto(link, nil); err != nil || string(got) != "package p\n" {
		t.Fatalf("symlink: %q, %v", got, err)
	}
}

func TestReadIntoFileGrowingAfterStat(t *testing.T) {
	path := filepath.Join(t.TempDir(), "grow.go")
	if err := os.WriteFile(path, []byte("package p\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_APPEND, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	fd, err := syscall.Open(path, syscall.O_RDONLY|syscall.O_CLOEXEC, 0)
	if err != nil {
		t.Fatal(err)
	}
	var st syscall.Stat_t
	if err := syscall.Fstat(fd, &st); err != nil {
		t.Fatal(err)
	}
	_ = syscall.Close(fd)
	tail := strings.Repeat("// appended\n", 2000)
	if _, err := f.WriteString(tail); err != nil {
		t.Fatal(err)
	}
	got, err := readInto(path, make([]byte, 0, st.Size+1))
	if err != nil || string(got) != "package p\n"+tail {
		t.Fatalf("grown file: %d bytes, %v", len(got), err)
	}
}

func TestReadIntoEqualsOSReadFileOnGOROOT(t *testing.T) {
	if testing.Short() {
		t.Skip("walks GOROOT/src")
	}
	var buf []byte
	n := 0
	err := filepath.WalkDir(filepath.Join(build.Default.GOROOT, "src"), func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") {
			return err
		}
		want, werr := os.ReadFile(path)
		got, gerr := readInto(path, buf)
		if (werr == nil) != (gerr == nil) || !bytes.Equal(got, want) {
			t.Fatalf("%s: %d bytes, %v; os.ReadFile %d bytes, %v", path, len(got), gerr, len(want), werr)
		}
		if gerr == nil {
			buf = got[:0]
		}
		n++
		return nil
	})
	if err != nil || n < 1000 {
		t.Fatalf("walked %d files: %v", n, err)
	}
}
