package cgobuild_test

import (
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/versatile-sh/vxc/lint/app"
	"github.com/versatile-sh/vxc/lint/app/internal/vxlinttest"
	"github.com/versatile-sh/vxc/lint/app/typedhost"
)

const (
	precheckBad    = "package bad\n\nvar N int = \"no\"\n"
	precheckConfig = "version: \"2\"\nlinters:\n  default: none\n  enable: [govet]\n"
)

func riskyModule(n int, extra map[string]string) map[string]string {
	files := map[string]string{"go.mod": "module example.com/m\n\ngo 1.22\n", ".golangci.yml": precheckConfig, "bad/b.go": precheckBad}
	for i := range n {
		files[fmt.Sprintf("risk%d/p.go", i)] = fmt.Sprintf("package risk%d\n\nimport \"encoding/json\"\n\nfunc V() ([]byte, error) { return json.Marshal(%d) }\n", i, i)
		files[fmt.Sprintf("risk%d/empty.s", i)] = ""
	}
	for name, src := range extra {
		files[name] = src
	}
	return files
}

func lintHere(t *testing.T, args ...string) (code int, stdout, stderr string) {
	t.Helper()
	var o, e strings.Builder
	code = (app.Tool{Host: typedhost.Host{}}).Main("vxlint", append(append([]string{"-delegate=false", "-no-cache"}, args...), "./..."), &o, &e)
	return code, o.String(), e.String()
}

func exportCalls(calls []string) []string {
	return slices.DeleteFunc(calls, func(l string) bool { return !strings.Contains(l, "-export") })
}

func TestAnIllTypedModuleWithoutCgoExportsOnlyTheBrokenPackage(t *testing.T) {
	t.Setenv("GOFLAGS", "")
	calls := vxlinttest.RecordedCalls(t, "")
	dir := t.TempDir()
	vxlinttest.Write(t, dir, riskyModule(4, nil))
	t.Chdir(dir)
	code, out, errOut := lintHere(t)
	if code != 1 || !strings.Contains(out, "bad/b.go:3:13") {
		t.Fatalf("exit %d\nstdout %s\nstderr %s", code, out, errOut)
	}
	exports := exportCalls(calls())
	if len(exports) != 1 || strings.Contains(exports[0], "risk") || !strings.HasSuffix(exports[0], "/bad") {
		t.Errorf("a module without cgo must keep the narrow export of the broken package only:\n%s", strings.Join(exports, "\n"))
	}
}

func TestATimeoutStillReportsTheTypeErrorWhenRiskyPackagesAreSlowToBuild(t *testing.T) {
	needCC(t)
	real, err := exec.LookPath("go")
	if err != nil {
		t.Fatal(err)
	}
	dep := t.TempDir()
	vxlinttest.Write(t, dep, map[string]string{"go.mod": "module example.com/cdep\n\ngo 1.22\n", "c/c.go": cgoKeyC})
	for _, tc := range []struct {
		name  string
		files map[string]string
		cgo   string
	}{
		{name: "no cgo", cgo: "1"},
		{name: "a cgo package importing a risky package", files: map[string]string{"c/c.go": strings.Replace(cgoKeyC, "import \"unsafe\"\n", "import (\n\t\"unsafe\"\n\n\t\"example.com/m/risk0\"\n)\n\nvar _ = risk0.V\n", 1)}, cgo: "1"},
		{name: "a cgo package", files: map[string]string{"c/c.go": cgoKeyC}, cgo: "1"},
		{name: "cgo behind an inactive build tag", files: map[string]string{"c/c.go": "//go:build windows\n\n" + cgoKeyC}, cgo: "1"},
		{name: "cgo with CGO_ENABLED=0", files: map[string]string{"c/c.go": cgoKeyC}, cgo: "0"},
		{name: "a cgo dependency module", files: map[string]string{
			"go.mod":  "module example.com/m\n\ngo 1.22\n\nrequire example.com/cdep v0.0.0\n\nreplace example.com/cdep => " + dep + "\n",
			"root.go": "package m\n\nimport (\n\t\"unsafe\"\n\n\t\"example.com/cdep/c\"\n)\n\nfunc Free(p unsafe.Pointer) { c.Free(p) }\n",
		}, cgo: "1"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("GOFLAGS", "")
			t.Setenv("GOPROXY", "off")
			t.Setenv("GOWORK", "off")
			t.Setenv("CGO_ENABLED", tc.cgo)
			bin := t.TempDir()
			script := "#!/bin/sh\ncase \"$*\" in *-export*risk*) exec sleep 20 ;; esac\nexec " + real + " \"$@\"\n"
			if err := os.WriteFile(filepath.Join(bin, "go"), []byte(script), 0o755); err != nil {
				t.Fatal(err)
			}
			t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
			dir := t.TempDir()
			vxlinttest.Write(t, dir, riskyModule(4, tc.files))
			t.Chdir(dir)
			start := time.Now()
			code, out, errOut := lintHere(t, "-timeout", "8s")
			if code != 1 || !strings.Contains(out, "bad/b.go:3:13") {
				t.Fatalf("after %s: exit %d\nstdout %s\nstderr %s", time.Since(start).Round(time.Millisecond), code, out, errOut)
			}
		})
	}
}

func TestTestsOffKeepsTestsOutOfTheCompileCheck(t *testing.T) {
	needCC(t)
	t.Setenv("CGO_ENABLED", "1")
	t.Setenv("GOFLAGS", "")
	t.Setenv("GOPROXY", "off")
	calls := vxlinttest.RecordedCalls(t, "")
	dir := t.TempDir()
	files := riskyModule(1, map[string]string{
		".golangci.yml":   precheckConfig + "run:\n  tests: false\n",
		"c/c.go":          cgoKeyC,
		"risk0/p_test.go": "package risk0\n\nimport (\n\t\"net\"\n\t\"testing\"\n)\n\nfunc TestV(t *testing.T) { _ = net.IPv4len }\n",
	})
	delete(files, "bad/b.go")
	vxlinttest.Write(t, dir, files)
	t.Chdir(dir)
	if code, out, errOut := lintHere(t); code != 0 {
		t.Fatalf("exit %d\nstdout %s\nstderr %s", code, out, errOut)
	}
	var checks []string
	for _, l := range exportCalls(calls()) {
		if strings.Contains(l, "-json=ImportPath,Error,DepsErrors") {
			checks = append(checks, l)
		}
	}
	if len(checks) == 0 {
		t.Fatal("a clean graph with an assembly package ran no compile check, so the guard proves nothing")
	}
	for _, l := range checks {
		if strings.Contains(l, "-test") {
			t.Errorf("run.tests: false, yet the compile check built test variants: %s", l)
		}
	}
}

func TestModuleFilesStayUnchangedWhenTheGoEnvironmentSelectsModMode(t *testing.T) {
	needCC(t)
	gomod := "module example.com/m\n\ngo 1.22\n\nreplace example.com/testdep => ./testdep\n"
	for _, tc := range []struct {
		name, goflags string
		saved         bool
		config        string
	}{
		{name: "saved in the go env file", saved: true},
		{name: "quoted GOFLAGS", goflags: "'-mod=mod'"},
		{name: "plain GOFLAGS", goflags: "-mod=mod"},
		{name: "config", config: "run:\n  modules-download-mode: mod\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("CGO_ENABLED", "1")
			t.Setenv("GOPROXY", "off")
			t.Setenv("GOWORK", "off")
			t.Setenv("GOFLAGS", tc.goflags)
			dir := t.TempDir()
			goenv := filepath.Join(t.TempDir(), "go.env")
			saved := ""
			if tc.saved {
				saved = "GOFLAGS=-mod=mod\n"
			}
			if err := os.WriteFile(goenv, []byte(saved), 0o644); err != nil {
				t.Fatal(err)
			}
			t.Setenv("GOENV", goenv)
			vxlinttest.Write(t, dir, riskyModule(1, map[string]string{
				".golangci.yml":   precheckConfig + tc.config,
				"go.mod":          gomod,
				"testdep/go.mod":  "module example.com/testdep\n\ngo 1.22\n",
				"testdep/p.go":    "package testdep\n\nconst V = 1\n",
				"c/c.go":          cgoKeyC,
				"risk0/p_test.go": "package risk0\n\nimport (\n\t\"testing\"\n\n\t\"example.com/testdep\"\n)\n\nfunc TestV(t *testing.T) { _ = testdep.V }\n",
			}))
			t.Chdir(dir)
			code, out, errOut := lintHere(t, "-typed-engine", "subprocess", "-typed-executable", filepath.Join(dir, "missing"))
			if code == 0 {
				t.Fatalf("the missing typed executable did not fail the run:\nstdout %s\nstderr %s", out, errOut)
			}
			if got, _ := os.ReadFile(filepath.Join(dir, "go.mod")); string(got) != gomod {
				t.Errorf("go.mod changed:\n%s", got)
			}
			if _, err := os.Stat(filepath.Join(dir, "go.sum")); !os.IsNotExist(err) {
				t.Errorf("go.sum was created or read wrongly: %v", err)
			}
		})
	}
}

func TestTestsOffPreprocessesNoCgoOfATestOnlyDependency(t *testing.T) {
	needCC(t)
	t.Setenv("CGO_ENABLED", "1")
	t.Setenv("GOFLAGS", "")
	t.Setenv("GOPROXY", "off")
	t.Setenv("GOWORK", "off")
	calls := vxlinttest.RecordedCalls(t, "")
	dep, dir := t.TempDir(), t.TempDir()
	vxlinttest.Write(t, dep, map[string]string{"go.mod": "module example.com/cdep\n\ngo 1.22\n", "c/c.go": cgoKeyC})
	vxlinttest.Write(t, dir, map[string]string{
		"go.mod":        "module example.com/m\n\ngo 1.22\n\nrequire example.com/cdep v0.0.0\n\nreplace example.com/cdep => " + dep + "\n",
		".golangci.yml": precheckConfig + "run:\n  tests: false\n",
		"root.go":       "package m\n\nconst N = 1\n",
		"root_test.go":  "package m\n\nimport (\n\t\"testing\"\n\n\t\"example.com/cdep/c\"\n)\n\nfunc TestFree(t *testing.T) { c.Free(nil) }\n",
	})
	t.Chdir(dir)
	if code, out, errOut := lintHere(t); code != 0 {
		t.Fatalf("exit %d\nstdout %s\nstderr %s", code, out, errOut)
	}
	for _, l := range calls() {
		if strings.Contains(l, "-compiled") && strings.Contains(l, "example.com/cdep") || strings.Contains(l, "-test") && strings.Contains(l, "-export") {
			t.Errorf("run.tests: false, yet a go command worked on the test-only graph: %s", l)
		}
	}
}

const secondRunShapePrefix = "TestASecondRunRegeneratesNoCgoWith"

type secondRunShape struct {
	goflags, config string
	vendor          bool
	args            []string
	asm             map[string]string
}

var secondRunShapes = map[string]secondRunShape{
	"TestASecondRunRegeneratesNoCgoWithAssemblySelectedByATagInGOFLAGS":         {goflags: "-tags=selected", asm: map[string]string{"asm/gate.s": "//go:build selected\n"}},
	"TestASecondRunRegeneratesNoCgoWithAssemblySelectedByAQuotedTagInGOFLAGS":   {goflags: "'-tags=selected'", asm: map[string]string{"asm/gate.s": "//go:build selected\n"}},
	"TestASecondRunRegeneratesNoCgoWithAGcOnlyDirectiveInTheTestsOfADependency": {args: []string{"./cmd"}, asm: map[string]string{"asm/p_test.go": "package asm\n\nimport (\n\t\"testing\"\n\t_ \"unsafe\"\n)\n\n//go:linkname nano\nfunc nano() int64 { return 1 }\n\nfunc TestNano(t *testing.T) { _ = nano() }\n"}},
	"TestASecondRunRegeneratesNoCgoWithAnSxFileOfACgoDependency":                {asm: map[string]string{"asm/asm.go": "package asm\n\n/*\n#include <stdlib.h>\n*/\nimport \"C\"\nimport \"syscall\"\n\nfunc Pid() int { return syscall.Getpid() }\n", "asm/empty.sx": ""}},
	"TestASecondRunRegeneratesNoCgoWithVendorInTheConfigOverModModInGOFLAGS":    {goflags: "-mod=mod", config: "run:\n  modules-download-mode: vendor\n", vendor: true},
	"TestASecondRunRegeneratesNoCgoWithReadonlyInTheConfigOverModModInGOFLAGS":  {goflags: "-mod=mod", config: "run:\n  modules-download-mode: readonly\n"},
	"TestASecondRunRegeneratesNoCgoWithASubdirectoryOfTheModuleAsThePattern":    {args: []string{"./cmd"}},
}

func TestASecondRunRegeneratesNoCgoWithAssemblySelectedByATagInGOFLAGS(t *testing.T) {
	secondRunRegeneratesNoCgo(t)
}

func TestASecondRunRegeneratesNoCgoWithAssemblySelectedByAQuotedTagInGOFLAGS(t *testing.T) {
	secondRunRegeneratesNoCgo(t)
}

func TestASecondRunRegeneratesNoCgoWithAGcOnlyDirectiveInTheTestsOfADependency(t *testing.T) {
	secondRunRegeneratesNoCgo(t)
}

func TestASecondRunRegeneratesNoCgoWithAnSxFileOfACgoDependency(t *testing.T) {
	secondRunRegeneratesNoCgo(t)
}

func TestASecondRunRegeneratesNoCgoWithVendorInTheConfigOverModModInGOFLAGS(t *testing.T) {
	secondRunRegeneratesNoCgo(t)
}

func TestASecondRunRegeneratesNoCgoWithReadonlyInTheConfigOverModModInGOFLAGS(t *testing.T) {
	secondRunRegeneratesNoCgo(t)
}

func TestASecondRunRegeneratesNoCgoWithASubdirectoryOfTheModuleAsThePattern(t *testing.T) {
	secondRunRegeneratesNoCgo(t)
}

func TestEverySecondRunShapeRunsAsItsOwnTest(t *testing.T) {
	out, err := exec.CommandContext(t.Context(), os.Args[0], "-test.list", "^"+secondRunShapePrefix).Output()
	if err != nil {
		t.Fatalf("listing the tests of this binary: %v", err)
	}
	tests := slices.DeleteFunc(strings.Fields(string(out)), func(n string) bool { return !strings.HasPrefix(n, secondRunShapePrefix) })
	if got, want := slices.Sorted(slices.Values(tests)), slices.Sorted(maps.Keys(secondRunShapes)); !slices.Equal(got, want) {
		t.Errorf("every second-run shape needs a test of its name and every such test a shape:\ntests  %v\nshapes %v", got, want)
	}
}

func secondRunRegeneratesNoCgo(t *testing.T) {
	t.Helper()
	needCC(t)
	tc, ok := secondRunShapes[t.Name()]
	if !ok {
		t.Fatalf("no second-run shape is named %s", t.Name())
	}
	t.Setenv("CGO_ENABLED", "1")
	t.Setenv("GOCACHE", t.TempDir())
	t.Setenv("GOFLAGS", "")
	t.Setenv("GOPROXY", "off")
	t.Setenv("GOWORK", "off")
	compiles := countCCompiles(t)
	dep, dir, cache := t.TempDir(), t.TempDir(), t.TempDir()
	vxlinttest.Write(t, dep, map[string]string{"go.mod": "module example.com/cdep\n\ngo 1.22\n", "c/c.go": cgoKeyC})
	files := map[string]string{
		"go.mod":         "module example.com/m\n\ngo 1.22\n",
		".golangci.yml":  precheckConfig + tc.config,
		"c/c.go":         strings.Replace(cgoKeyC, "import \"unsafe\"\n", "import (\n\t\"unsafe\"\n\n\t\"example.com/m/asm\"\n)\n\nvar _ = asm.Pid\n", 1),
		"cmd/main.go":    "package main\n\nimport \"example.com/m/c\"\n\nfunc main() { c.Free(nil) }\n",
		"asm/asm.go":     cgoKeyAsm,
		"asm/empty.s":    "",
		"other/other.go": cgoKeyOther,
	}
	if tc.asm != nil {
		delete(files, "asm/empty.s")
		maps.Copy(files, tc.asm)
	}
	if tc.vendor {
		files["go.mod"] = "module example.com/m\n\ngo 1.22\n\nrequire example.com/cdep v0.0.0\n\nreplace example.com/cdep => " + dep + "\n"
		files["cmd/main.go"] = "package main\n\nimport (\n\t\"example.com/cdep/c\"\n\tlocal \"example.com/m/c\"\n)\n\nfunc main() { c.Free(nil); local.Free(nil) }\n"
	}
	vxlinttest.Write(t, dir, files)
	t.Chdir(dir)
	if tc.vendor {
		if out, err := exec.Command("go", "mod", "vendor").CombinedOutput(); err != nil {
			t.Fatalf("go mod vendor: %v\n%s", err, out)
		}
	}
	t.Setenv("GOFLAGS", tc.goflags)
	args := append([]string{"-delegate=false", "-cache-dir", cache}, tc.args...)
	if len(tc.args) == 0 {
		args = append(args, "./...")
	}
	run := func() {
		t.Helper()
		var o, e strings.Builder
		if code := (app.Tool{Host: typedhost.Host{}}).Main("vxlint", args, &o, &e); code != 0 {
			t.Fatalf("exit %d\n%s\n%s", code, o.String(), e.String())
		}
	}
	run()
	cold := compiles()
	if cold == 0 {
		t.Fatal("the cold run compiled no C file through CC, so the count proves nothing")
	}
	vxlinttest.Write(t, dir, map[string]string{"other/other.go": strings.Replace(cgoKeyOther, "1", "2", 1)})
	run()
	if again := compiles() - cold; again != 0 {
		t.Errorf("the second run compiled %d C files again; the cgo sources did not change", again)
	}
}

func TestAnEmptyModuleWritesNoGoWarning(t *testing.T) {
	t.Setenv("GOFLAGS", "")
	real, err := exec.LookPath("go")
	if err != nil {
		t.Fatal(err)
	}
	bin := t.TempDir()
	log := filepath.Join(bin, "stderr")
	if err := os.WriteFile(filepath.Join(bin, "go"), []byte("#!/bin/sh\nexec "+real+" \"$@\" 2>>"+log+"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	dir := t.TempDir()
	vxlinttest.Write(t, dir, map[string]string{"go.mod": "module example.com/m\n\ngo 1.22\n", ".golangci.yml": precheckConfig})
	t.Chdir(dir)
	_, out, errOut := lintHere(t)
	if got, _ := os.ReadFile(log); len(got) > 0 || strings.Contains(errOut, "go: warning") {
		t.Errorf("an empty module made the go command warn:\ngo stderr %s\nstdout %s\nstderr %s", got, out, errOut)
	}
}

func TestACgoPackageWithADependencyOnlyTheCompilerRejectsReportsIt(t *testing.T) {
	needCC(t)
	t.Setenv("CGO_ENABLED", "1")
	t.Setenv("GOFLAGS", "")
	dir := t.TempDir()
	vxlinttest.Write(t, dir, map[string]string{
		"go.mod":        "module example.com/m\n\ngo 1.22\n",
		".golangci.yml": precheckConfig,
		"dep/d.go":      "package dep\n\nfunc N() int\n",
		"cg/c.go":       strings.Replace(strings.Replace(cgoKeyC, "import \"unsafe\"\n", "import \"unsafe\"\n\nimport \"example.com/m/dep\"\n", 1), "C.free(p)", "C.free(p); _ = dep.N()", 1),
		"cg/c_test.go":  "package c\n\nimport \"testing\"\n\nfunc TestFree(t *testing.T) { Free(nil) }\n",
	})
	t.Chdir(dir)
	code, out, errOut := lintHere(t)
	want := "dep/d.go:1: : # example.com/m/dep\ndep/d.go:3:6: missing function body (typecheck)\npackage dep\n"
	if code != 1 || !strings.HasPrefix(out, want) {
		t.Fatalf("exit %d, want 1 and stdout starting with\n%s\ngot\n%s\nstderr %s", code, want, out, errOut)
	}
}

func needCC(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("gcc"); err == nil {
		return
	}
	if _, err := exec.LookPath("cc"); err == nil {
		return
	}
	if os.Getenv("VXC_SKIP_CGO_TESTS") != "" {
		t.Skip("no C compiler")
	}
	t.Fatal("no C compiler: install gcc, or set VXC_SKIP_CGO_TESTS=1")
}

func TestASecondRunRegeneratesNoCgoOfADependencyModule(t *testing.T) {
	t.Setenv("CGO_ENABLED", "1")
	t.Setenv("GOCACHE", t.TempDir())
	t.Setenv("GOFLAGS", "")
	t.Setenv("GOPROXY", "off")
	t.Setenv("GOWORK", "off")
	compiles := countCCompiles(t)
	calls := vxlinttest.RecordedCalls(t, "")
	dep, dir, cache := t.TempDir(), t.TempDir(), t.TempDir()
	vxlinttest.Write(t, dep, map[string]string{"go.mod": "module example.com/cdep\n\ngo 1.22\n", "c/c.go": cgoKeyC})
	vxlinttest.Write(t, dir, map[string]string{
		"go.mod":         "module example.com/m\n\ngo 1.22\n\nrequire example.com/cdep v0.0.0\n\nreplace example.com/cdep => " + dep + "\n",
		".golangci.yml":  precheckConfig,
		"root.go":        "package m\n\nimport (\n\t\"unsafe\"\n\n\t\"example.com/cdep/c\"\n)\n\nfunc Free(p unsafe.Pointer) { c.Free(p) }\n",
		"asm/asm.go":     cgoKeyAsm,
		"asm/empty.s":    "",
		"other/other.go": cgoKeyOther,
	})
	t.Chdir(dir)
	run := func() {
		t.Helper()
		var o, e strings.Builder
		if code := (app.Tool{Host: typedhost.Host{}}).Main("vxlint", []string{"-delegate=false", "-cache-dir", cache, "./..."}, &o, &e); code != 0 {
			t.Fatalf("exit %d\n%s\n%s", code, o.String(), e.String())
		}
	}
	run()
	cold := compiles()
	if cold == 0 {
		t.Fatal("the cold run compiled no C file through CC, so the count proves nothing")
	}
	vxlinttest.Write(t, dir, map[string]string{"other/other.go": strings.Replace(cgoKeyOther, "1", "2", 1)})
	run()
	if again := compiles() - cold; again != 0 {
		t.Errorf("the second run compiled %d C files of the dependency's cgo again; its sources did not change:\n%s", again, strings.Join(calls(), "\n"))
	}
}

func TestAnIllTypedModuleWithPureGoDependenciesExportsOnlyTheBrokenPackage(t *testing.T) {
	t.Setenv("GOFLAGS", "")
	t.Setenv("GOPROXY", "off")
	t.Setenv("GOWORK", "off")
	calls := vxlinttest.RecordedCalls(t, "")
	dep, dir := t.TempDir(), t.TempDir()
	vxlinttest.Write(t, dep, map[string]string{"go.mod": "module example.com/pure\n\ngo 1.22\n", "p/p.go": "package p\n\nconst V = 1\n"})
	vxlinttest.Write(t, dir, riskyModule(4, map[string]string{
		"go.mod":   "module example.com/m\n\ngo 1.22\n\nrequire example.com/pure v0.0.0\n\nreplace example.com/pure => " + dep + "\n",
		"use/u.go": "package use\n\nimport \"example.com/pure/p\"\n\nconst V = p.V\n",
	}))
	t.Chdir(dir)
	code, out, errOut := lintHere(t)
	if code != 1 || !strings.Contains(out, "bad/b.go:3:13") {
		t.Fatalf("exit %d\nstdout %s\nstderr %s", code, out, errOut)
	}
	exports := exportCalls(calls())
	if len(exports) != 1 || strings.Contains(exports[0], "risk") || !strings.HasSuffix(exports[0], "/bad") {
		t.Errorf("no package of the run uses cgo, so only the broken package is exported:\n%s", strings.Join(exports, "\n"))
	}
}

func TestASecondRunRegeneratesNoCgoOfACgoPackageThatImportsAnother(t *testing.T) {
	t.Setenv("CGO_ENABLED", "1")
	t.Setenv("GOCACHE", t.TempDir())
	t.Setenv("GOFLAGS", "")
	t.Setenv("GOPROXY", "off")
	t.Setenv("GOWORK", "off")
	compiles := countCCompiles(t)
	calls := vxlinttest.RecordedCalls(t, "")
	dir, cache := t.TempDir(), t.TempDir()
	vxlinttest.Write(t, dir, map[string]string{
		"go.mod":         "module example.com/m\n\ngo 1.22\n",
		".golangci.yml":  precheckConfig,
		"root/c.go":      strings.Replace(cgoKeyC, "package c", "package root", 1),
		"lang/l.go":      "package lang\n\n/*\nint answer(void) { return 42; }\n*/\nimport \"C\"\n\nimport \"example.com/m/root\"\n\nvar Free = root.Free\n\nfunc Answer() int { return int(C.answer()) }\n",
		"lang2/l.go":     "package lang2\n\n/*\nint answer(void) { return 43; }\n*/\nimport \"C\"\n\nimport \"example.com/m/root\"\n\nvar Free = root.Free\n\nfunc Answer() int { return int(C.answer()) }\n",
		"use/use.go":     "package use\n\nimport \"example.com/m/lang\"\n\nfunc Answer() int { return lang.Answer() }\n",
		"use/empty.s":    "",
		"other/other.go": cgoKeyOther,
	})
	t.Chdir(dir)
	run := func() {
		t.Helper()
		var o, e strings.Builder
		if code := (app.Tool{Host: typedhost.Host{}}).Main("vxlint", []string{"-delegate=false", "-cache-dir", cache, "./..."}, &o, &e); code != 0 {
			t.Fatalf("exit %d\n%s\n%s", code, o.String(), e.String())
		}
	}
	run()
	cold := compiles()
	if cold == 0 {
		t.Fatal("the cold run compiled no C file through CC, so the count proves nothing")
	}
	vxlinttest.Write(t, dir, map[string]string{"other/other.go": strings.Replace(cgoKeyOther, "1", "2", 1)})
	run()
	if again := compiles() - cold; again != 0 {
		t.Errorf("the second run compiled %d C files again; the cgo sources did not change:\n%s", again, strings.Join(calls(), "\n"))
	}
	for _, l := range calls() {
		if strings.Contains(l, "-export") && slices.Contains(strings.Fields(l), "example.com/m/lang2") {
			t.Errorf("a cgo package that no compile check builds was built: %s", l)
		}
	}
}

func TestTheEarlyExportBuildsNothingTheGoCommandDoesNotSelect(t *testing.T) {
	needCC(t)
	for _, tc := range []struct {
		name  string
		files map[string]string
	}{
		{name: "an uppercase .S file in a package without cgo", files: map[string]string{"asm/x.S": ""}},
		{name: "a directory named like a .syso file", files: map[string]string{"asm/d.syso/keep": ""}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("CGO_ENABLED", "1")
			t.Setenv("GOFLAGS", "")
			t.Setenv("GOPROXY", "off")
			t.Setenv("GOWORK", "off")
			calls := vxlinttest.RecordedCalls(t, "")
			dir := t.TempDir()
			files := map[string]string{
				"go.mod":        "module example.com/m\n\ngo 1.22\n",
				".golangci.yml": precheckConfig,
				"c/c.go":        strings.Replace(cgoKeyC, "import \"unsafe\"\n", "import (\n\t\"unsafe\"\n\n\t\"example.com/m/asm\"\n)\n\nvar _ = asm.Pid\n", 1),
				"asm/asm.go":    cgoKeyAsm,
			}
			maps.Copy(files, tc.files)
			vxlinttest.Write(t, dir, files)
			t.Chdir(dir)
			if code, out, errOut := lintHere(t); code != 0 {
				t.Fatalf("exit %d\nstdout %s\nstderr %s", code, out, errOut)
			}
			if exports := exportCalls(calls()); len(exports) > 0 {
				t.Errorf("the go command selects no assembly, yet the run built archives:\n%s", strings.Join(exports, "\n"))
			}
		})
	}
}

func TestATimeoutKeepsTheAssemblyDiagnosticWhenTheEarlyExportIsSlow(t *testing.T) {
	needCC(t)
	real, err := exec.LookPath("go")
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("CGO_ENABLED", "1")
	t.Setenv("GOFLAGS", "")
	t.Setenv("GOPROXY", "off")
	t.Setenv("GOWORK", "off")
	bin := t.TempDir()
	script := "#!/bin/sh\ncase \"$*\" in *\"-export -json=ImportPath \"*) exec sleep 20 ;; esac\nexec " + real + " \"$@\"\n"
	if err := os.WriteFile(filepath.Join(bin, "go"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	dir := t.TempDir()
	vxlinttest.Write(t, dir, map[string]string{
		"go.mod":        "module example.com/m\n\ngo 1.22\n",
		".golangci.yml": precheckConfig,
		"risk/p.go":     "package risk\n\nfunc N() int\n",
		"risk/risk.s":   "TEXT invalid\n",
		"c/c.go":        strings.Replace(cgoKeyC, "import \"unsafe\"\n", "import (\n\t\"unsafe\"\n\n\t\"example.com/m/risk\"\n)\n\nvar _ = risk.N\n", 1),
	})
	t.Chdir(dir)
	start := time.Now()
	code, out, errOut := lintHere(t, "-timeout", "8s")
	if code != 1 || !strings.Contains(out, "risk/risk.s:1: expect two or three operands for TEXT") {
		t.Fatalf("after %s: exit %d\nstdout %s\nstderr %s", time.Since(start).Round(time.Millisecond), code, out, errOut)
	}
}
