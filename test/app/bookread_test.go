//go:build unix

package app

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

func TestTheRunStartsReadingTheCostBookBeforeAnythingAsksForIt(t *testing.T) {
	dir := t.TempDir()
	o := options{cache: dir, root: "/repo"}
	sum := sha256.Sum256([]byte(o.root))
	path := filepath.Join(dir, "costs", hex.EncodeToString(sum[:])+".json")
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := syscall.Mkfifo(path, 0o600); err != nil {
		t.Fatal("no named pipes:", err)
	}
	o = o.withBookRead(t.Context())
	written := make(chan error, 1)
	go func() {
		w, err := os.OpenFile(path, os.O_WRONLY, 0)
		if err == nil {
			_, err = w.WriteString(`{"entries":{},"tests":{}}`)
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
		t.Fatal("the cost book was not read at startup: the read runs serially on the critical path again")
	}
	first, second := o.costBook(), o.costBook()
	if first != second {
		t.Fatal("one run must share one cost book")
	}
}

func TestADryRunDoesNotReadTheCostBook(t *testing.T) {
	if (options{cache: t.TempDir(), root: "/repo", dry: true}).withBookRead(t.Context()).book != nil {
		t.Fatal("a dry run reads no book")
	}
}
