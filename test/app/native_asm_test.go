package app_test

import (
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
)

var asmModule = map[string]string{
	"s/s.go":           "package s\n\nconst base = 40\n",
	"s/answer.go":      "//go:build amd64 || arm64\n\npackage s\n\nfunc Answer() int\n",
	"s/stub.go":        "//go:build !amd64 && !arm64\n\npackage s\n\nfunc Answer() int { return 42 }\n",
	"s/answer_amd64.s": "#include \"textflag.h\"\n#include \"go_asm.h\"\n\nTEXT ·Answer(SB),NOSPLIT,$0-8\n\tMOVQ $(const_base+2), AX\n\tMOVQ AX, ret+0(FP)\n\tRET\n",
	"s/answer_arm64.s": "#include \"textflag.h\"\n#include \"go_asm.h\"\n\nTEXT ·Answer(SB),NOSPLIT,$0-8\n\tMOVD $(const_base+2), R0\n\tMOVD R0, ret+0(FP)\n\tRET\n",
	"s/s_test.go":      "package s\n\nimport \"testing\"\n\nfunc TestAnswer(t *testing.T) {\n\tif got := Answer(); got != 42 {\n\t\tt.Fatalf(\"Answer() = %d\", got)\n\t}\n}\n\nfunc TestWrong(t *testing.T) {\n\tif Answer() == 42 {\n\t\tt.Error(\"assembly ran\")\n\t}\n}\n",
	"s/x_test.go":      "package s_test\n\nimport (\n\t\"testing\"\n\n\t\"example.com/m/s\"\n)\n\nfunc TestExternalAnswer(t *testing.T) {\n\tif s.Answer() != 42 {\n\t\tt.Fatal(\"external\")\n\t}\n}\n",
}

func TestAnAssemblyPackageIsNativeAndRunsAsGoTestRunsIt(t *testing.T) {
	if runtime.GOARCH != "amd64" && runtime.GOARCH != "arm64" {
		t.Skip("the fixture has assembly for amd64 and arm64 only")
	}
	dir := committed(t, asmModule)
	for _, flags := range [][]string{{"-count=1"}, {"-count=1", "-json"}, {"-count=1", "-race"}} {
		goCode, want, _ := goTestFull(t, dir, slices.Concat(flags, []string{"./a", "./s"})...)
		calls := goSpy(t)
		tf := filepath.Join(t.TempDir(), "trace.json")
		code, got, errOut := run(t, dir, slices.Concat([]string{"-all", "-build", "native", "-trace", tf, "./a", "./s", "--"}, flags)...)
		if runs, compiles := goTestCalls(t, calls); len(runs)+len(compiles) > 0 {
			t.Fatalf("%v: vxtest spawned go test on the native path: %q %q", flags, runs, compiles)
		}
		w, g := goTestTimes.ReplaceAllString(want, "T"), goTestTimes.ReplaceAllString(got, "T")
		if slices.Contains(flags, "-json") {
			w, g = strings.Join(normalizeJSON(want), "\n"), strings.Join(normalizeJSON(got), "\n")
		}
		if code != goCode || w != g {
			t.Fatalf("%v: exit go test %d, vxtest %d\ngo test:\n%s\nvxtest:\n%s\nstderr %q", flags, goCode, code, w, g, errOut)
		}
		if linkedByGo(t, tf, "example.com/m/s") {
			t.Fatalf("%v: example.com/m/s was linked by go test -c", flags)
		}
	}
}
