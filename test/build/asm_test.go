package build_test

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/versatile-sh/vxc/test/build"
)

var asmFiles = map[string]string{
	"p/p.go":           "package p\n\nconst base = 40\n",
	"p/answer.go":      "//go:build amd64 || arm64\n\npackage p\n\nfunc Answer() int\n",
	"p/stub.go":        "//go:build !amd64 && !arm64\n\npackage p\n\nfunc Answer() int { return 42 }\n",
	"p/defs_amd64.h":   "#define OFFSET 2\n",
	"p/defs_arm64.h":   "#define OFFSET 2\n",
	"p/answer_amd64.s": "#include \"textflag.h\"\n#include \"go_asm.h\"\n\nTEXT ·Answer(SB),NOSPLIT,$0-8\n\tMOVQ $(const_base+2), AX\n\tMOVQ AX, ret+0(FP)\n\tRET\n",
	"p/answer_arm64.s": "#include \"textflag.h\"\n#include \"go_asm.h\"\n\nTEXT ·Answer(SB),NOSPLIT,$0-8\n\tMOVD $(const_base+2), R0\n\tMOVD R0, ret+0(FP)\n\tRET\n",
	"p/p_test.go":      "package p\n\nimport \"testing\"\n\nfunc TestAnswer(t *testing.T) {\n\tif got := Answer(); got != 42 {\n\t\tt.Fatalf(\"Answer() = %d\", got)\n\t}\n\tt.Log(\"assembled\")\n}\n",
	"p/x_test.go":      "package p_test\n\nimport (\n\t\"testing\"\n\n\t\"example.com/m/p\"\n)\n\nfunc TestExternalAnswer(t *testing.T) {\n\tif p.Answer() != 42 {\n\t\tt.Fatal(\"external\")\n\t}\n}\n",
}

func TestAnAssemblyPackageBuildsAndRunsLikeGoTestsBinary(t *testing.T) {
	if runtime.GOARCH != "amd64" && runtime.GOARCH != "arm64" {
		t.Skip("the fixture has assembly for amd64 and arm64 only")
	}
	environ := env(t)
	dir := setup(t, fixture{goVersion: "1.27", files: asmFiles})
	pdir := filepath.Join(dir, "p")
	ref := filepath.Join(t.TempDir(), "ref.test")
	goTestC(t, pdir, ref)
	bin := filepath.Join(t.TempDir(), "native.test")
	pkg := build.Package{
		ImportPath: "example.com/m/p", Dir: pdir, ModulePath: "example.com/m", GoVersion: "1.27",
		GoFiles: []string{"answer.go", "p.go"}, TestGoFiles: []string{"p_test.go"}, XTestGoFiles: []string{"x_test.go"},
		SFiles: []string{"answer_" + runtime.GOARCH + ".s"},
	}
	prebuilt, assembled := t.TempDir(), t.TempDir()
	if err := build.Build(t.Context(), build.Request{Package: pkg, Binary: bin, Work: prebuilt, Env: environ}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(prebuilt, "variant.obj")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("the variant was assembled although go list -export built it: %v", err)
	}
	fuzzed := filepath.Join(t.TempDir(), "fuzz.test")
	if err := build.Build(t.Context(), build.Request{Package: pkg, Binary: fuzzed, Work: assembled, Env: environ, Instrument: build.Instrument{Fuzz: true}}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(assembled, "variant.obj", "defs_GOARCH.h")); err != nil {
		t.Fatalf("the %s header was not copied as defs_GOARCH.h: %v", runtime.GOARCH, err)
	}
	for _, native := range []string{bin, fuzzed} {
		for _, args := range [][]string{{"-test.v=true"}, {}} {
			wantCode, want := runBinary(t, ref, pdir, args...)
			gotCode, got := runBinary(t, native, pdir, args...)
			want, got = durations.ReplaceAllString(want, "D"), durations.ReplaceAllString(got, "D")
			if wantCode != gotCode || want != got {
				t.Errorf("%s %v: exit go test -c %d, native %d\ngo test -c:\n%s\nnative:\n%s", filepath.Base(native), args, wantCode, gotCode, want, got)
			}
		}
	}
}

func TestAnAssemblyErrorNamesThePackage(t *testing.T) {
	if runtime.GOARCH != "amd64" {
		t.Skip("the broken fixture is amd64 assembly")
	}
	environ := env(t)
	files := map[string]string{
		"p/p.go":      "package p\n\nfunc F()\n",
		"p/f_amd64.s": "TEXT ·F(SB),0,$0-0\n\tNOTANINSTRUCTION\n\tRET\n",
		"p/p_test.go": "package p\n\nimport \"testing\"\n\nfunc TestF(t *testing.T) {}\n",
	}
	dir := setup(t, fixture{goVersion: "1.27", files: files})
	pkg := build.Package{ImportPath: "example.com/m/p", Dir: filepath.Join(dir, "p"), ModulePath: "example.com/m", GoVersion: "1.27", GoFiles: []string{"p.go"}, TestGoFiles: []string{"p_test.go"}, SFiles: []string{"f_amd64.s"}}
	err := build.Build(t.Context(), build.Request{Package: pkg, Binary: filepath.Join(t.TempDir(), "p.test"), Work: t.TempDir(), Env: environ})
	var ce *build.CompileError
	if !errors.As(err, &ce) || ce.Package != "example.com/m/p" {
		t.Fatalf("got %v, want a CompileError for example.com/m/p", err)
	}
}
