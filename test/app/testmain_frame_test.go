package app_test

import (
	"strings"
	"testing"
)

func TestTheTestMainFrameIsNamedAsGoTestNamesIt(t *testing.T) {
	dir := committed(t, map[string]string{
		"p/p.go":      "package p\n",
		"p/p_test.go": "package p\n\nimport (\n\t\"fmt\"\n\t\"os\"\n\t\"runtime\"\n\t\"testing\"\n)\n\nfunc TestMain(m *testing.M) {\n\t_, file, line, _ := runtime.Caller(1)\n\tfmt.Println(\"main frame\", file, line)\n\tos.Exit(m.Run())\n}\n\nfunc TestP(t *testing.T) {}\n",
		"x/x.go":      "package x\n",
		"x/x_test.go": "package x_test\n\nimport (\n\t\"fmt\"\n\t\"os\"\n\t\"runtime\"\n\t\"testing\"\n)\n\nfunc TestMain(m *testing.M) {\n\t_, file, line, _ := runtime.Caller(1)\n\tfmt.Println(\"main frame\", file, line)\n\tos.Exit(m.Run())\n}\n\nfunc TestX(t *testing.T) {}\n",
	})
	pkgs := []string{"./p", "./x"}
	goCode, want, _ := goTestFull(t, dir, append([]string{"-count=1", "-v"}, pkgs...)...)
	code, got, errOut := run(t, dir, append(append([]string{"-all", "-build", "native"}, pkgs...), "--", "-count=1", "-v")...)
	w, g := goTestTimes.ReplaceAllString(want, "T"), goTestTimes.ReplaceAllString(got, "T")
	if code != goCode || w != g || strings.Count(g, "main frame _testmain.go ") != 2 {
		t.Fatalf("exit go test %d, vxtest %d\ngo test:\n%s\nvxtest:\n%s\nstderr %q", goCode, code, w, g, errOut)
	}
}
