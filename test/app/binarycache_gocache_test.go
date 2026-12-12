package app_test

import (
	"crypto/sha256"
	"os"
	"path/filepath"
	"testing"
)

func keptSums(t *testing.T, goCache string) map[string][32]byte {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(goCache, "vxtest", "bin", "*", "*"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no kept test binary under the go build cache: %v %v", files, err)
	}
	sums := map[string][32]byte{}
	for _, f := range files {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		sums[filepath.Base(f)] = sha256.Sum256(raw)
	}
	return sums
}

func TestKeptTestBinariesLiveInTheGoBuildCacheAndASecondFreshResultCacheLinksNothing(t *testing.T) {
	dir := coverRepo(t, map[string]string{
		"go.mod":      "module example.com/m\n\ngo 1.24\n",
		"a/a.go":      "package a\n\nfunc A() int { return 1 }\n",
		"a/a_test.go": "package a\n\nimport \"testing\"\n\nfunc TestA(t *testing.T) {\n\tif A() != 1 {\n\t\tt.Fatal()\n\t}\n}\n",
	})
	t.Setenv("VXTEST_BINARY_CACHE", "")
	goCache := t.TempDir()
	t.Setenv("GOCACHE", goCache)
	args := func(cache string) []string {
		return []string{"-all", "-build", "native", "-cache", cache, "./...", "--", "-count=1"}
	}
	firstCache := t.TempDir()
	if code, out, errOut := run(t, dir, args(firstCache)...); code != 0 {
		t.Fatalf("first run: code %d out %q err %q", code, out, errOut)
	}
	first := keptSums(t, goCache)
	if _, err := os.Stat(filepath.Join(firstCache, "bin")); err == nil {
		t.Fatal("kept binaries were written to the result cache directory")
	}
	code, out, errOut := run(t, dir, args(t.TempDir())...)
	if code != 0 || !linkedNothing.MatchString(errOut) {
		t.Fatalf("second run with another fresh result cache must link nothing: code %d out %q err %q", code, out, errOut)
	}
	second := keptSums(t, goCache)
	for name, sum := range first {
		if second[name] != sum {
			t.Fatalf("kept binary %s changed under the second run", name)
		}
	}
	freshCache := t.TempDir()
	t.Setenv("GOCACHE", freshCache)
	if code, out, errOut := run(t, dir, args(t.TempDir())...); code != 0 {
		t.Fatalf("fresh link: code %d out %q err %q", code, out, errOut)
	}
	for name, sum := range keptSums(t, freshCache) {
		if first[name] != sum {
			t.Fatalf("a fresh link of %s is not byte-identical to the kept binary", name)
		}
	}
}
