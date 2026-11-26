package app

import (
	"net"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/versatile-sh/vxc/lint/typedapi"
)

func listenSilent(t *testing.T, sock string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(sock), 0o700); err != nil {
		t.Fatal(err)
	}
	ln, err := new(net.ListenConfig).Listen(t.Context(), "unix", sock)
	if err != nil {
		t.Fatal(err)
	}
	held := make(chan net.Conn, 64)
	t.Cleanup(func() {
		_ = ln.Close()
		for c := range held {
			_ = c.Close()
		}
	})
	go func() {
		defer close(held)
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			held <- c
		}
	}()
}

func TestDaemonThatNeverAnswersFailsTheClient(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("TMPDIR", t.TempDir())
	sock, err := socketPath()
	if err != nil {
		t.Fatal(err)
	}
	listenSilent(t, sock)
	old := daemonReplyTimeout
	daemonReplyTimeout = 200 * time.Millisecond
	t.Cleanup(func() { daemonReplyTimeout = old })

	done := make(chan error, 1)
	go func() {
		_, err := Tool{}.askDaemon(placement{}, typedapi.Request{Names: []string{"printf"}})
		done <- err
	}()
	select {
	case err := <-done:
		if err == nil {
			t.Fatal("a daemon that never answers gave a result")
		}
	case <-time.After(10 * time.Second):
		t.Fatal("askDaemon waits forever on a daemon that never answers")
	}
}

func TestStopOfASilentDaemonReturns(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("TMPDIR", t.TempDir())
	sock, err := socketPath()
	if err != nil {
		t.Fatal(err)
	}
	listenSilent(t, sock)
	old := daemonReplyTimeout
	daemonReplyTimeout = 200 * time.Millisecond
	t.Cleanup(func() { daemonReplyTimeout = old })

	done := make(chan error, 1)
	go func() { done <- stopDaemon(sock) }()
	select {
	case <-done:
	case <-time.After(10 * time.Second):
		t.Fatal("stopDaemon waits forever on a daemon that never answers")
	}
}
