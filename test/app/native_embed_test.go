package app_test

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

var embedModule = map[string]string{
	"e/e.go":           "package e\n\nimport \"embed\"\n\n//go:embed greeting.txt\nvar Greeting string\n\n//go:embed static\nvar Static embed.FS\n",
	"e/greeting.txt":   "hello\n",
	"e/static/a.txt":   "a\n",
	"e/static/.hidden": "h\n",
	"e/e_test.go":      "package e\n\nimport (\n\t\"io/fs\"\n\t\"testing\"\n)\n\nfunc TestStatic(t *testing.T) {\n\tif _, err := fs.ReadFile(Static, \"static/.hidden\"); err == nil {\n\t\tt.Fatal(\"hidden file embedded\")\n\t}\n\tif Greeting != \"hello\\n\" {\n\t\tt.Fatal(Greeting)\n\t}\n}\n\nfunc TestWrong(t *testing.T) {\n\tif Greeting == \"hello\\n\" {\n\t\tt.Error(\"embedded\")\n\t}\n}\n",
	"e/x_test.go":      "package e_test\n\nimport (\n\t_ \"embed\"\n\t\"testing\"\n)\n\n//go:embed static/a.txt\nvar a string\n\nfunc TestExternal(t *testing.T) {\n\tif a != \"a\\n\" {\n\t\tt.Fatal(a)\n\t}\n}\n",
}

func TestAnEmbedPackageIsNativeAndRunsAsGoTestRunsIt(t *testing.T) {
	dir := committed(t, embedModule)
	for _, flags := range [][]string{{"-count=1"}, {"-count=1", "-json"}, {"-count=1", "-cover"}} {
		goCode, want, _ := goTestFull(t, dir, slices.Concat(flags, []string{"./a", "./e"})...)
		calls := goSpy(t)
		tf := filepath.Join(t.TempDir(), "trace.json")
		code, got, errOut := run(t, dir, slices.Concat([]string{"-all", "-build", "native", "-trace", tf, "./a", "./e", "--"}, flags)...)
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
		if linkedByGo(t, tf, "example.com/m/e") {
			t.Fatalf("%v: example.com/m/e was linked by go test -c", flags)
		}
	}
}
