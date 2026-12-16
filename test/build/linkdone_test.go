//go:build linux && amd64

package build

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func fakeLinker(t *testing.T, script string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "link")
	if err := os.WriteFile(path, []byte("#!/bin/sh\n"+script), 0o700); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestStartLinkerReturnsWhenTheBinaryIsComplete(t *testing.T) {
	dir := t.TempDir()
	gate, after := filepath.Join(dir, "gate"), filepath.Join(dir, "after")
	linker := fakeLinker(t, `eval "printf x >&$VXDONE"; until [ -e `+gate+` ]; do :; done; echo done > `+after+"\n")
	locks, wait := lockForTest(t)
	if err := (compiler{}).startLinker(t.Context(), dir, "link", linker, nil, os.Environ(), locks); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(after); err == nil {
		t.Fatal("the linker had ended")
	}
	if err := os.WriteFile(gate, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	wait()
	if _, err := os.Stat(after); err != nil {
		t.Fatal("wait did not wait for the linker")
	}
}

func TestStartLinkerGivesTheLinkersError(t *testing.T) {
	err := compiler{work: "w"}.startLinker(t.Context(), t.TempDir(), "p", fakeLinker(t, "echo main.main: undefined; exit 2\n"), nil, os.Environ(), nil)
	ce, ok := errors.AsType[*CompileError](err)
	if !ok || ce.Tool != "link" || ce.Package != "p" || !strings.Contains(ce.Output, "main.main: undefined") {
		t.Fatalf("got %#v", err)
	}
}

func TestStartLinkerTakesALinkerThatSaysNothing(t *testing.T) {
	if err := (compiler{}).startLinker(t.Context(), t.TempDir(), "p", fakeLinker(t, "exit 0\n"), nil, os.Environ(), nil); err != nil {
		t.Fatal(err)
	}
}

func TestStartLinkerEndsWithItsContextOnlyBeforeTheBinaryIsComplete(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if err := (compiler{}).startLinker(ctx, t.TempDir(), "p", fakeLinker(t, "while :; do :; done\n"), nil, os.Environ(), nil); !errors.Is(err, context.Canceled) {
		t.Fatalf("got %v", err)
	}
	ctx, cancel = context.WithCancel(t.Context())
	dir := t.TempDir()
	gate, after := filepath.Join(dir, "gate"), filepath.Join(dir, "after")
	locks, wait := lockForTest(t)
	err := compiler{}.startLinker(ctx, dir, "p", fakeLinker(t, `eval "printf x >&$VXDONE"; until [ -e `+gate+` ]; do :; done; echo done > `+after+"\n"), nil, os.Environ(), locks)
	if err != nil {
		t.Fatal(err)
	}
	cancel()
	if err := os.WriteFile(gate, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	wait()
	if _, err := os.Stat(after); err != nil {
		t.Fatal("the end of the run stopped the linker")
	}
}

func lockForTest(t *testing.T) (locks []*os.File, wait func()) {
	t.Helper()
	name := filepath.Join(t.TempDir(), linkerLock)
	f, ok := lockedFile(name, true)
	if !ok {
		t.Fatal("no lock")
	}
	return []*os.File{f}, func() {
		t.Helper()
		_ = f.Close()
		for {
			if unlock, ok := tryLock(name, true); ok {
				unlock()
				return
			}
			if !pause(t.Context()) {
				t.Fatal("the linker holds its lock for ever")
			}
		}
	}
}
