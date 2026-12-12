package build_test

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/test/build"
)

func TestOneBatchBuildsEachPackageAsItsOwnResolveDoes(t *testing.T) {
	environ := env(t)
	dir := setup(t, fixture{goVersion: "1.27", files: map[string]string{
		"p/p.go":      "package p\n",
		"q/q.go":      "package q\n\nimport _ \"example.com/m/p\"\n",
		"p/x_test.go": "package p_test\n\nimport (\n\t\"testing\"\n\n\t_ \"example.com/m/q\"\n)\n\nfunc TestQ(t *testing.T) {}\n",
		"r/r.go":      "package r\n\nimport \"strings\"\n\nfunc Up(s string) string { return strings.ToUpper(s) }\n",
		"r/r_test.go": "package r\n\nimport (\n\t\"testing\"\n\n\t_ \"example.com/m/q\"\n)\n\nfunc TestUp(t *testing.T) {\n\tif Up(\"a\") != \"A\" {\n\t\tt.Fatal(\"up\")\n\t}\n}\n",
	}})
	p := build.Package{ImportPath: "example.com/m/p", Dir: filepath.Join(dir, "p"), ModulePath: "example.com/m", GoVersion: "1.27", GoFiles: []string{"p.go"}, XTestGoFiles: []string{"x_test.go"}}
	r := build.Package{ImportPath: "example.com/m/r", Dir: filepath.Join(dir, "r"), ModulePath: "example.com/m", GoVersion: "1.27", GoFiles: []string{"r.go"}, TestGoFiles: []string{"r_test.go"}}
	batch, err := build.Resolve(t.Context(), dir, environ, build.Instrument{}, []build.Package{p, r})
	if err != nil {
		t.Fatal(err)
	}
	work := filepath.Join(t.TempDir(), "w")
	binary := func(b *build.Batch, in build.Instrument, pkg build.Package) ([]byte, error) {
		if err := os.RemoveAll(work); err != nil {
			t.Fatal(err)
		}
		bin := filepath.Join(t.TempDir(), "p.test")
		if err := build.Build(t.Context(), build.Request{Package: pkg, Binary: bin, Work: work, Env: environ, Instrument: in, Batch: b}); err != nil {
			return nil, err
		}
		return os.ReadFile(bin)
	}
	for _, pkg := range []build.Package{p, r} {
		alone, err := binary(nil, build.Instrument{}, pkg)
		if err != nil {
			t.Fatalf("%s alone: %v", pkg.ImportPath, err)
		}
		batched, err := binary(batch, build.Instrument{}, pkg)
		if err != nil {
			t.Fatalf("%s in the batch: %v", pkg.ImportPath, err)
		}
		if !bytes.Equal(alone, batched) {
			t.Fatalf("%s built from the batch differs from %s built alone", pkg.ImportPath, pkg.ImportPath)
		}
	}
	cover := build.Instrument{Cover: &build.Cover{Mode: "set"}}
	covered, err := build.Resolve(t.Context(), dir, environ, cover, []build.Package{p, r})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := binary(covered, cover, p); err != nil {
		t.Fatalf("p in the cover batch: got %v, want q recompiled natively against the instrumented p", err)
	}
	if _, err := binary(covered, cover, r); err != nil {
		t.Fatalf("r in the cover batch with p: %v", err)
	}
}

func TestATestWhoseDependencyImportsItLinksGosRecompiledVariants(t *testing.T) {
	environ := env(t)
	dir := setup(t, fixture{goVersion: "1.27", files: map[string]string{
		"p/p.go":      "package p\n\nfunc Base() int { return 1 }\n",
		"p/p_test.go": "package p\n\nfunc inner() int { return Base() + 1 }\n",
		"q/q.go":      "package q\n\nimport \"example.com/m/p\"\n\nfunc Twice() int { return 2 * p.Base() }\n",
		"p/x_test.go": "package p_test\n\nimport (\n\t\"testing\"\n\n\t\"example.com/m/q\"\n)\n\nfunc TestTwice(t *testing.T) {\n\tif q.Twice() != 2 {\n\t\tt.Fatal(\"twice\")\n\t}\n}\n",
		"p/y_test.go": "package p\n\nimport \"testing\"\n\nfunc TestInner(t *testing.T) {\n\tif inner() != 2 {\n\t\tt.Fatal(\"inner\")\n\t}\n}\n",
	}})
	p := build.Package{ImportPath: "example.com/m/p", Dir: filepath.Join(dir, "p"), ModulePath: "example.com/m", GoVersion: "1.27", GoFiles: []string{"p.go"}, TestGoFiles: []string{"p_test.go", "y_test.go"}, XTestGoFiles: []string{"x_test.go"}}
	batch, err := build.Resolve(t.Context(), dir, environ, build.Instrument{}, []build.Package{p})
	if err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(t.TempDir(), "p.test")
	if err := build.Build(t.Context(), build.Request{Package: p, Binary: bin, Work: t.TempDir(), Env: environ, Batch: batch}); err != nil {
		t.Fatalf("q imports p and p's tests import q: got %v, want go's recompiled q [p.test] linked natively (a go test -c fallback starts after the whole batch)", err)
	}
	if code, out := runBinary(t, bin, p.Dir, "-test.v"); code != 0 || !strings.Contains(out, "--- PASS: TestTwice") || !strings.Contains(out, "--- PASS: TestInner") {
		t.Fatalf("code %d out %q", code, out)
	}
	cover := build.Instrument{Cover: &build.Cover{Mode: "set"}}
	covered, err := build.Resolve(t.Context(), dir, environ, cover, []build.Package{p})
	if err != nil {
		t.Fatal(err)
	}
	if err := build.Build(t.Context(), build.Request{Package: p, Binary: bin, Work: t.TempDir(), Env: environ, Instrument: cover, Batch: covered}); err != nil {
		t.Fatalf("p under -cover: got %v, want q recompiled natively against the instrumented p", err)
	}
	if code, out := runBinary(t, bin, p.Dir, "-test.v"); code != 0 || !strings.Contains(out, "--- PASS: TestTwice") {
		t.Fatalf("cover run: code %d out %q", code, out)
	}
}

func TestABatchAsksGoOnceForEnvAndOnceForItsList(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the go shim is a shell script")
	}
	goBin, err := exec.LookPath("go")
	if err != nil {
		t.Fatal(err)
	}
	shim, log := t.TempDir(), filepath.Join(t.TempDir(), "calls")
	script := "#!/bin/sh\necho \"$1\" >> " + log + "\nexec " + goBin + " \"$@\"\n"
	if err := os.WriteFile(filepath.Join(shim, "go"), []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", shim+string(os.PathListSeparator)+os.Getenv("PATH"))
	environ := env(t)
	files := map[string]string{}
	var pkgs []build.Package
	for _, n := range []string{"a", "b", "c", "d"} {
		files[n+"/"+n+".go"] = "package " + n + "\n"
		files[n+"/"+n+"_test.go"] = "package " + n + "\n\nimport \"testing\"\n\nfunc TestN(t *testing.T) {}\n"
	}
	dir := setup(t, fixture{goVersion: "1.27", files: files})
	for _, n := range []string{"a", "b", "c", "d"} {
		pkgs = append(pkgs, build.Package{ImportPath: "example.com/m/" + n, Dir: filepath.Join(dir, n), ModulePath: "example.com/m", GoVersion: "1.27", GoFiles: []string{n + ".go"}, TestGoFiles: []string{n + "_test.go"}})
	}
	if _, err := build.Resolve(t.Context(), dir, environ, build.Instrument{}, pkgs); err != nil {
		t.Fatal(err)
	}
	calls, err := os.ReadFile(log)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Fields(string(calls)); slices.Compare(sorted(got), []string{"env", "list"}) != 0 {
		t.Fatalf("go calls for 4 packages: %v, want env once and list once (two lists compile the same packages twice)", got)
	}
}

func sorted(s []string) []string {
	slices.Sort(s)
	return s
}
