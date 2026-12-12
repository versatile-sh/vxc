package build_test

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/versatile-sh/vxc/test/build"
)

var cgoFiles = map[string]string{
	"p/c.go":      "package p\n\n// #cgo CFLAGS: -DBASE=40\n// #include \"h.h\"\n// static int twice(int x) { return 2*x; }\nimport \"C\"\n\nfunc Twice(x int) int { return int(C.twice(C.int(x))) }\n\nfunc Answer() int { return int(C.answer()) }\n",
	"p/plain.go":  "package p\n\nfunc Plain() int { return Twice(1) }\n",
	"p/h.h":       "int answer(void);\n",
	"p/answer.c":  "#include \"h.h\"\nint answer(void) { return BASE + 2; }\n",
	"p/p_test.go": "package p\n\nimport \"testing\"\n\nfunc TestTwice(t *testing.T) {\n\tif Twice(2) != 4 || Plain() != 2 {\n\t\tt.Fatal(\"twice\")\n\t}\n\tt.Log(\"cgo ran\")\n}\n",
	"p/x_test.go": "package p_test\n\nimport (\n\t\"testing\"\n\n\t\"example.com/m/p\"\n)\n\nfunc TestAnswer(t *testing.T) {\n\tif p.Answer() != 42 {\n\t\tt.Fatal(p.Answer())\n\t}\n}\n",
}

func cgoPackage(dir string) build.Package {
	return build.Package{
		ImportPath: "example.com/m/p", Dir: filepath.Join(dir, "p"), ModulePath: "example.com/m", GoVersion: "1.27",
		GoFiles: []string{"plain.go"}, CgoFiles: []string{"c.go"}, TestGoFiles: []string{"p_test.go"}, XTestGoFiles: []string{"x_test.go"},
	}
}

func needCgo(t *testing.T) {
	t.Helper()
	if out, err := exec.CommandContext(t.Context(), "go", "env", "CGO_ENABLED").Output(); err != nil || string(out) != "1\n" {
		if os.Getenv("VXC_SKIP_CGO") != "" {
			t.Skip("cgo is disabled")
		}
		t.Fatalf("cgo is disabled, set VXC_SKIP_CGO to skip: %v", err)
	}
}

func TestACgoPackageBuildsAndRunsLikeGoTestsBinary(t *testing.T) {
	needCgo(t)
	environ := env(t)
	dir := setup(t, fixture{goVersion: "1.27", files: cgoFiles})
	pkg := cgoPackage(dir)
	for _, flags := range [][]string{nil, {"-race"}} {
		in := build.Instrument{Race: len(flags) > 0}
		ref := filepath.Join(t.TempDir(), "ref.test")
		goTestC(t, pkg.Dir, ref, flags...)
		bin := filepath.Join(t.TempDir(), "native.test")
		if err := build.Build(t.Context(), build.Request{Package: pkg, Binary: bin, Work: t.TempDir(), Env: environ, Instrument: in}); err != nil {
			t.Fatal(err)
		}
		for _, args := range [][]string{{"-test.v=true"}, {}} {
			wantCode, want := runBinary(t, ref, pkg.Dir, args...)
			gotCode, got := runBinary(t, bin, pkg.Dir, args...)
			want, got = durations.ReplaceAllString(want, "D"), durations.ReplaceAllString(got, "D")
			if wantCode != gotCode || want != got {
				t.Errorf("race %v %v: exit go test -c %d, native %d\ngo test -c:\n%s\nnative:\n%s", in.Race, args, wantCode, gotCode, want, got)
			}
		}
	}
}

func TestACErrorNamesThePackage(t *testing.T) {
	needCgo(t)
	environ := env(t)
	files := map[string]string{
		"p/c.go":      "package p\n\n// int broken(void) { return }\nimport \"C\"\n",
		"p/p_test.go": "package p\n\nimport \"testing\"\n\nfunc TestB(t *testing.T) {}\n",
	}
	dir := setup(t, fixture{goVersion: "1.27", files: files})
	pkg := build.Package{ImportPath: "example.com/m/p", Dir: filepath.Join(dir, "p"), ModulePath: "example.com/m", GoVersion: "1.27", CgoFiles: []string{"c.go"}, TestGoFiles: []string{"p_test.go"}}
	err := build.Build(t.Context(), build.Request{Package: pkg, Binary: filepath.Join(t.TempDir(), "p.test"), Work: t.TempDir(), Env: environ})
	var ce *build.CompileError
	if !errors.As(err, &ce) || ce.Package != "example.com/m/p" {
		t.Fatalf("got %v, want a CompileError for example.com/m/p", err)
	}
}
