package app_test

import (
	"bytes"
	"context"
	"strings"
	"testing"
	"time"

	"github.com/versatile-sh/vxc/test/app"
)

func finishes(t *testing.T, dir string, ctx context.Context, args ...string) (int, string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(ctx, 3*time.Minute)
	defer cancel()
	var out, errOut bytes.Buffer
	code := app.Test(ctx, dir, args, &out, &errOut)
	if ctx.Err() != nil {
		t.Fatalf("the run did not finish before its deadline: the vet gate stayed closed: %q %q", out.String(), errOut.String())
	}
	return code, out.String() + errOut.String()
}

func TestTheVetGateOpensOnEveryExitPathOfARun(t *testing.T) {
	env(t)
	dir := t.TempDir()
	write(t, dir, map[string]string{
		"go.mod":          "module example.com/g\n\ngo 1.24\n",
		"ok/ok.go":        "package ok\n",
		"ok/ok_test.go":   "package ok\n\nimport \"testing\"\n\nfunc TestOK(t *testing.T) {}\n",
		"nt/nt.go":        "package nt\n",
		"bad/bad.go":      "package bad\n\nvar X int = \"s\"\n",
		"bad/bad_test.go": "package bad\n\nimport \"testing\"\n\nfunc TestBad(t *testing.T) {}\n",
	})
	git(t, dir, "init", "-q", "-b", "main")
	cache := t.TempDir()

	t.Run("a cold run that builds and runs a test", func(t *testing.T) {
		if code, out := finishes(t, dir, t.Context(), "-cache", cache, "./ok"); code != 0 {
			t.Fatalf("code %d: %s", code, out)
		}
	})
	t.Run("a rerun where every result is cached", func(t *testing.T) {
		code, out := finishes(t, dir, t.Context(), "-cache", cache, "./ok")
		if code != 0 || !strings.Contains(out, "(cached)") {
			t.Fatalf("code %d: %s", code, out)
		}
	})
	t.Run("a package without test files, so nothing is missed", func(t *testing.T) {
		if code, out := finishes(t, dir, t.Context(), "-cache", cache, "./nt"); code != 0 {
			t.Fatalf("code %d: %s", code, out)
		}
	})
	t.Run("a package that does not compile", func(t *testing.T) {
		if code, out := finishes(t, dir, t.Context(), "-cache", cache, "./bad"); code == 0 {
			t.Fatalf("code 0: %s", out)
		}
	})
	t.Run("a run whose context is cancelled", func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		var out bytes.Buffer
		done := make(chan struct{})
		go func() {
			app.Test(ctx, dir, []string{"-cache", t.TempDir(), "./ok"}, &out, &out)
			close(done)
		}()
		select {
		case <-done:
		case <-time.After(3 * time.Minute):
			t.Fatal("a cancelled run did not return")
		}
	})
}
