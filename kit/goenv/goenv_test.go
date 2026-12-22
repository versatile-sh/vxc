package goenv_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/versatile-sh/vxc/kit/goenv"
)

func put(t *testing.T, path, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestKeyFollowsEveryPlaceGoEnvReads(t *testing.T) {
	top := t.TempDir()
	bin, sdk, dir := filepath.Join(top, "bin"), filepath.Join(top, "sdk"), filepath.Join(top, "work", "m")
	put(t, filepath.Join(bin, "go"), "#!/bin/sh\n")
	if err := os.Chmod(filepath.Join(bin, "go"), 0o700); err != nil {
		t.Fatal(err)
	}
	put(t, filepath.Join(dir, "go.mod"), "module m\n")
	environ := []string{"PATH=" + bin, "GOROOT=" + sdk, "GOENV=" + filepath.Join(top, "env")}
	last, ok := goenv.Key(dir, environ)
	if !ok {
		t.Fatal("no key with a go command in PATH")
	}
	if again, _ := goenv.Key(dir, environ); again != last {
		t.Fatal("the key changed with nothing changed")
	}
	for _, file := range []string{"env", "sdk/go.env", "work/m/go.mod", "work/go.work", "work/mise.toml"} {
		put(t, filepath.Join(top, file), "changed\n")
		now, _ := goenv.Key(dir, environ)
		if now == last {
			t.Errorf("a change of %s kept the key", file)
		}
		last = now
	}
	if now, _ := goenv.Key(dir, append(environ, "GOFLAGS=-tags=x")); now == last {
		t.Error("GOFLAGS kept the key")
	}
	other := filepath.Join(top, "other")
	put(t, filepath.Join(top, "env"), "GOROOT="+other+"\n")
	stored := []string{environ[0], environ[2]}
	last, _ = goenv.Key(dir, stored)
	put(t, filepath.Join(other, "go.env"), "changed\n")
	if now, _ := goenv.Key(dir, stored); now == last {
		t.Error("the go.env of a GOROOT of the env file kept the key")
	}
	if _, ok := goenv.Key(dir, []string{"PATH=" + top}); ok {
		t.Error("a key without a go command")
	}
}

func TestModCacheAsksTheVariablesThenTheEnvFileThenGOPATH(t *testing.T) {
	file := filepath.Join(t.TempDir(), "env")
	vars := map[string]string{"GOENV": file}
	get := func(k string) string { return vars[k] }
	vars["GOPATH"] = "one" + string(os.PathListSeparator) + "two"
	if got, want := goenv.ModCache(get), filepath.Join("one", "pkg", "mod"); got != want {
		t.Errorf("got %s, want %s", got, want)
	}
	put(t, file, "GOMODCACHE=stored\nGOPATH=other\n")
	if got := goenv.ModCache(get); got != "stored" {
		t.Errorf("got %s, want the one of the env file", got)
	}
	vars["GOMODCACHE"] = "set"
	if got := goenv.ModCache(get); got != "set" {
		t.Errorf("got %s, want the variable", got)
	}
}
