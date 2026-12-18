package app_test

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/test/app"
)

func TestCacheCleanRemovesOnlyWhatVxtestKeepsInTheGoBuildCache(t *testing.T) {
	env(t)
	goCache, userCache := t.TempDir(), ownUserCache(t)
	t.Setenv("GOCACHE", goCache)
	bin, obj, goOwn := filepath.Join(goCache, "vxtest/bin/a/b"), filepath.Join(goCache, "vxtest/obj/s/x.a"), filepath.Join(goCache, "ab/cd-a")
	linker, other := filepath.Join(userCache, "vxc/linkers/k/link"), filepath.Join(userCache, "vxc/lint/k")
	for _, p := range []string{bin, obj, goOwn, linker, other} {
		if err := os.MkdirAll(filepath.Dir(p), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	var out, errOut bytes.Buffer
	code := app.CacheCmd(t.Context(), []string{"clean"}, &out, &errOut)
	if code != 0 || !strings.Contains(out.String(), filepath.Join(goCache, "vxtest")) {
		t.Fatalf("code %d out %q err %q", code, out.String(), errOut.String())
	}
	for _, p := range []string{filepath.Join(goCache, "vxtest"), filepath.Dir(filepath.Dir(linker))} {
		if _, err := os.Stat(p); err == nil {
			t.Errorf("%s is still there", p)
		}
	}
	for _, p := range []string{goOwn, other} {
		if _, err := os.Stat(p); err != nil {
			t.Errorf("an entry vxtest does not own must stay: %v", err)
		}
	}
}

func ownUserCache(t *testing.T) string {
	t.Helper()
	name := "XDG_CACHE_HOME"
	switch runtime.GOOS {
	case "windows":
		name = "LocalAppData"
	case "darwin":
		name = "HOME"
	}
	t.Setenv(name, t.TempDir())
	dir, err := os.UserCacheDir()
	if err != nil {
		t.Fatal(err)
	}
	return dir
}
