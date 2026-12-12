//go:build unix

package cost_test

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"

	"github.com/versatile-sh/vxc/test/cost"
)

func TestOpenLaterReadsTheBookBeforeAnyoneAsksForIt(t *testing.T) {
	dir := t.TempDir()
	sum := sha256.Sum256([]byte("/repo"))
	path := filepath.Join(dir, "costs", hex.EncodeToString(sum[:])+".json")
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := syscall.Mkfifo(path, 0o600); err != nil {
		t.Fatal("no named pipes:", err)
	}
	book := cost.OpenLater(dir, "/repo")
	written := make(chan error, 1)
	go func() {
		w, err := os.OpenFile(path, os.O_WRONLY, 0)
		if err == nil {
			_, err = w.WriteString(`{"entries":{"a":{"seconds":2,"rss_kib":1}},"tests":{}}`)
			err = errors.Join(err, w.Close())
		}
		written <- err
	}()
	select {
	case err := <-written:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the book was not being read before it was asked for: a read startup step runs serially again")
	}
	if e, ok := book().Get("a"); !ok || e.Seconds != 2 {
		t.Fatalf("entry %v %v", e, ok)
	}
	first, second := book(), book()
	if first != second {
		t.Fatal("OpenLater must return one book")
	}
}
