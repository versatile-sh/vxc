package resultcache_test

import (
	"bytes"
	"go/build"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/versatile-sh/vxc/kit/load"
	"github.com/versatile-sh/vxc/test/resultcache"
)

func TestEveryTestBinaryGetsASourceKey(t *testing.T) {
	dir := t.TempDir()
	for name, body := range map[string]string{
		"go.mod":      "module example.com/k\n\ngo 1.22\n",
		"a/a.go":      "package a\n",
		"a/a_test.go": "package a\n\nimport \"testing\"\n\nfunc TestA(t *testing.T) {}\n",
		"b/b.go":      "package b\n\nimport _ \"example.com/k/a\"\n",
		"b/x_test.go": "package b_test\n\nimport (\n\t\"testing\"\n\n\t_ \"example.com/k/b\"\n)\n\nfunc TestB(t *testing.T) {}\n",
	} {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(dir, name)), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	res, err := load.Load(load.Config{Dir: dir, GOROOT: build.Default.GOROOT, GOMODCACHE: t.TempDir(), GOOS: runtime.GOOS, GOARCH: runtime.GOARCH, GOWORK: "off", Tests: true, Workers: 2}, "./...")
	if err != nil {
		t.Fatal(err)
	}
	src := resultcache.Sources{Salt: []string{"s"}}
	keys := src.Keys(res.Packages)
	if len(keys) != 2 {
		t.Fatalf("keys for %v, want both test binaries: a source key needs no build", keys)
	}
	if err := os.WriteFile(filepath.Join(dir, "a", "left-by-a-test.txt"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if again := src.Keys(res.Packages); again["example.com/k/a"] != keys["example.com/k/a"] {
		t.Fatal("a file that is not a build input changed the key")
	}
	if err := os.WriteFile(filepath.Join(dir, "a", "b_test.go"), []byte("package a\n"), 0); err != nil {
		t.Fatal(err)
	}
	if _, keyed := src.Keys(res.Packages)["example.com/k/a"]; keyed {
		t.Fatal("an unreadable Go file in the package must leave it without a source key, so it is built and fails as in go test")
	}
	if err := os.Remove(filepath.Join(dir, "a", "b_test.go")); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "a", "a.go"), []byte("package a\n\nconst X = 1\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	again := src.Keys(res.Packages)
	if again["example.com/k/a"] == keys["example.com/k/a"] || again["example.com/k/b"] == keys["example.com/k/b"] {
		t.Fatal("a changed source of a must change the keys of a and of b, which imports it")
	}
}

func TestTheSameSourcesInAnotherDirectoryGetTheSameKeys(t *testing.T) {
	files := map[string]string{
		"go.mod":      "module example.com/k\n\ngo 1.22\n",
		"a/a.go":      "package a\n",
		"a/a_test.go": "package a\n\nimport \"testing\"\n\nfunc TestA(t *testing.T) {}\n",
	}
	keys := func() map[string][]byte {
		dir := t.TempDir()
		for name, body := range files {
			if err := os.MkdirAll(filepath.Dir(filepath.Join(dir, name)), 0o750); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600); err != nil {
				t.Fatal(err)
			}
		}
		res, err := load.Load(load.Config{Dir: dir, GOROOT: build.Default.GOROOT, GOMODCACHE: t.TempDir(), GOOS: runtime.GOOS, GOARCH: runtime.GOARCH, GOWORK: "off", Tests: true, Workers: 2}, "./...")
		if err != nil {
			t.Fatal(err)
		}
		out := map[string][]byte{}
		for p, k := range (resultcache.Sources{Salt: []string{"s"}}).Keys(res.Packages) {
			out[p] = []byte(k.String())
		}
		return out
	}
	first, second := keys(), keys()
	if len(first) != 1 || !bytes.Equal(first["example.com/k/a"], second["example.com/k/a"]) {
		t.Fatalf("the key of the same sources depends on the directory: %q against %q", first, second)
	}
}
