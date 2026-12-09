package app_test

import (
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

var cgoModule = map[string]string{
	"k/c.go":      "package k\n\n// #cgo CFLAGS: -DBASE=40\n// #include \"h.h\"\n// static int twice(int x) { return 2*x; }\nimport \"C\"\n\nfunc Twice(x int) int { return int(C.twice(C.int(x))) }\n\nfunc Answer() int { return int(C.answer()) }\n",
	"k/h.h":       "int answer(void);\n",
	"k/answer.c":  "#include \"h.h\"\nint answer(void) { return BASE + 2; }\n",
	"k/k_test.go": "package k\n\nimport \"testing\"\n\nfunc TestTwice(t *testing.T) {\n\tif Twice(2) != 4 {\n\t\tt.Fatal(\"twice\")\n\t}\n}\n\nfunc TestWrong(t *testing.T) {\n\tif Twice(1) == 2 {\n\t\tt.Error(\"C ran\")\n\t}\n}\n",
	"k/x_test.go": "package k_test\n\nimport (\n\t\"testing\"\n\n\t\"example.com/m/k\"\n)\n\nfunc TestAnswer(t *testing.T) {\n\tif k.Answer() != 42 {\n\t\tt.Fatal(k.Answer())\n\t}\n}\n",
}

func TestACgoPackageIsNativeAndRunsAsGoTestRunsIt(t *testing.T) {
	if out, err := exec.CommandContext(t.Context(), "go", "env", "CGO_ENABLED").Output(); err != nil || string(out) != "1\n" {
		t.Skip("cgo is disabled")
	}
	dir := committed(t, cgoModule)
	for _, flags := range [][]string{{"-count=1"}, {"-count=1", "-json"}, {"-count=1", "-race"}} {
		goCode, want, _ := goTestFull(t, dir, slices.Concat(flags, []string{"./a", "./k"})...)
		calls := goSpy(t)
		tf := filepath.Join(t.TempDir(), "trace.json")
		code, got, errOut := run(t, dir, slices.Concat([]string{"-all", "-build", "native", "-trace", tf, "./a", "./k", "--"}, flags)...)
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
		if linkedByGo(t, tf, "example.com/m/k") {
			t.Fatalf("%v: example.com/m/k was linked by go test -c", flags)
		}
	}
}
