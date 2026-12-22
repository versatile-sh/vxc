package app_test

import (
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/lint/app"
	"github.com/versatile-sh/vxc/lint/app/typedhost"
)

func illTypedModule(t *testing.T, extra map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	files := map[string]string{
		"go.mod":      "module example.com/m\n\ngo 1.22\n",
		"ok/ok.go":    "package ok\n\nfunc Missing() {}\n",
		"gen/gen.go":  "package gen\n\nimport \"embed\"\n\n//go:embed dist\nvar FS embed.FS\n",
		"user/use.go": "package user\n\nimport \"example.com/m/gen\"\n\nvar _ = gen.FS\n",
	}
	for k, v := range extra {
		files[k] = v
	}
	write(t, dir, files)
	return dir
}

func runIllTyped(t *testing.T, dir string) (code int, out, errOut string) {
	t.Helper()
	t.Chdir(dir)
	var o, e strings.Builder
	code = app.Tool{Host: typedhost.Host{}}.Main("vxlint", []string{"-delegate=false", "-no-cache", "-typed", "govet", "./..."}, &o, &e)
	return code, o.String(), e.String()
}

func TestAnIllTypedPackageSilencesEveryOtherFindingInTheRun(t *testing.T) {
	code, out, errOut := runIllTyped(t, illTypedModule(t, nil))
	if code != 1 {
		t.Fatalf("exit %d, want 1\n%s\n%s", code, out, errOut)
	}
	if !strings.Contains(out, "gen/gen.go:5:12: pattern dist: no matching files found") {
		t.Errorf("no typecheck line:\n%s", out)
	}
	if strings.Contains(out, "Missing") {
		t.Errorf("a finding of a well-typed package survived:\n%s", out)
	}
	if strings.Contains(out, "could not import") {
		t.Errorf("the importer was reported before its failing dependency:\n%s", out)
	}
}

func TestAnImportWithoutGoFilesIsReportedAtTheImporter(t *testing.T) {
	code, out, errOut := runIllTyped(t, illTypedModule(t, map[string]string{"nogo/x.go": "//go:build ignore\n\npackage nogo\n", "nogo/use/use.go": "package use\n\nimport _ \"example.com/m/nogo\"\n"}))
	if code != 1 {
		t.Fatalf("exit %d, want 1\n%s\n%s", code, out, errOut)
	}
	if !strings.Contains(out, "nogo/use/use.go:3:10: could not import example.com/m/nogo (-: build constraints exclude all Go files in nogo)") {
		t.Errorf("importer line missing:\n%s", out)
	}
}

func TestAnImportThatFailsToCompileNestsItsCompilerOutput(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, map[string]string{
		"go.mod":       "module example.com/m\n\ngo 1.22\n\nrequire example.com/dep v0.0.0\n\nreplace example.com/dep => ./dep\n",
		"ok/ok.go":     "package ok\n\nfunc Missing() {}\n",
		"cuse/cuse.go": "package cuse\n\nimport \"example.com/dep/cg\"\n\nfunc F(x string) { _ = x; var n int = cg.Level; _ = n }\n",
		"dep/go.mod":   "module example.com/dep\n\ngo 1.22\n",
		"dep/cg/cg.go": "package cg\n\n// #include \"vxc_missing_header.h\"\nimport \"C\"\n\nconst Level = 1\n",
	})
	code, out, errOut := runIllTyped(t, dir)
	if code != 1 {
		t.Fatalf("exit %d, want 1\n%s\n%s", code, out, errOut)
	}
	if !strings.Contains(out, "cuse/cuse.go:3:8: could not import example.com/dep/cg (-: # example.com/dep/cg") || !strings.Contains(out, "vxc_missing_header.h") {
		t.Errorf("compiler output not nested:\n%s", out)
	}
	if strings.Contains(out, "invalid type") || strings.Contains(out, "Missing") {
		t.Errorf("a follow-on or unrelated finding leaked:\n%s", out)
	}
}

func TestEveryBrokenPackageTiedAtTheLowestImportHeightIsReported(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, map[string]string{
		"go.mod": "module example.com/m\n\ngo 1.22\n",
		"a/a.go": "package a\n\nvar _ = undefinedA\n",
		"b/b.go": "package b\n\nvar _ = undefinedB\n\nfunc Padding() int { return 1 }\n",
		"c/c.go": "package c\n\nvar _ = undefinedC\n\nfunc Padding() int { return 1 }\n",
	})
	code, out, errOut := runIllTyped(t, dir)
	if code != 1 {
		t.Fatalf("exit %d, want 1\n%s\n%s", code, out, errOut)
	}
	if n := strings.Count(out, "undefined: undefined"); n != 3 {
		t.Errorf("want the three tied packages reported, got %d:\n%s", n, out)
	}
}

func TestTheBrokenPackageWithTheShortestImportChainIsReported(t *testing.T) {
	files := map[string]string{
		"go.mod":  "module example.com/m\n\ngo 1.22\n",
		"p1/p.go": "package p1\n\nimport (\n\t\"example.com/m/gen/m1\"\n\t\"example.com/m/k1\"\n\t\"example.com/m/k2\"\n\t\"example.com/m/k3\"\n)\n\nvar V = m1.X + k1.K + k2.K + k3.K\n",
		"p2/p.go": "package p2\n\nimport (\n\t\"example.com/m/gen/m2\"\n\t\"example.com/m/l1\"\n)\n\nvar V = m2.X + l1.L\n",
		"l1/l.go": "package l1\n\nimport \"example.com/m/l2\"\n\nconst L = l2.L\n",
		"l2/l.go": "package l2\n\nimport \"example.com/m/l3\"\n\nconst L = l3.L\n",
		"l3/l.go": "package l3\n\nconst L = 3\n",
		"q1/q.go": "package q1\n\nimport (\n\t\"unicode\"\n\n\t\"example.com/m/gen/n1\"\n)\n\nvar V = n1.X\n\nvar _ = unicode.IsUpper\n",
		"q2/q.go": "package q2\n\nimport (\n\t\"io\"\n\n\t\"example.com/m/gen/n2\"\n)\n\nvar V = n2.X\n\nvar _ = io.EOF\n",
		"k1/k.go": "package k1\n\nconst K = 1\n",
		"k2/k.go": "package k2\n\nconst K = 2\n",
		"k3/k.go": "package k3\n\nconst K = 3\n",
	}
	for name, drop := range map[string][]string{"local chain": {"q1/q.go", "q2/q.go"}, "standard library": {"p1/p.go", "p2/p.go"}} {
		t.Run(name, func(t *testing.T) {
			sub := t.TempDir()
			kept := map[string]string{}
			for k, v := range files {
				if !slices.Contains(drop, k) {
					kept[k] = v
				}
			}
			write(t, sub, kept)
			code, out, errOut := runIllTyped(t, sub)
			if code != 1 {
				t.Fatalf("exit %d, want 1\n%s\n%s", code, out, errOut)
			}
			want, other := "p1/p.go:4:2: could not import example.com/m/gen/m1", "p2/p.go"
			if name == "standard library" {
				want, other = "q1/q.go:6:2: could not import example.com/m/gen/n1", "q2/q.go"
			}
			if !strings.Contains(out, want) || strings.Contains(out, other) {
				t.Errorf("want only %q:\n%s", want, out)
			}
		})
	}
}

func TestEveryImportOfTiedBrokenPackagesIsReported(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, map[string]string{
		"go.mod": "module example.com/m\n\ngo 1.22\n",
		"a/a.go": "package a\n\nimport \"example.com/m/gen/api\"\n\nvar V = api.X\n",
		"c/c.go": "package c\n\nimport \"example.com/m/gen/other\"\n\nvar V = other.X\n",
		"e/e.go": "package e\n\nimport (\n\t\"example.com/m/gen/one\"\n\t\"example.com/m/gen/two\"\n)\n\nvar V = one.X + two.X\n",
	})
	code, out, errOut := runIllTyped(t, dir)
	if code != 1 {
		t.Fatalf("exit %d, want 1\n%s\n%s", code, out, errOut)
	}
	for _, want := range []string{"a/a.go:3:8: could not import example.com/m/gen/api", "c/c.go:3:8: could not import example.com/m/gen/other", "e/e.go:4:2: could not import example.com/m/gen/one", "e/e.go:5:2: could not import example.com/m/gen/two"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q:\n%s", want, out)
		}
	}
}

func TestAMissingImportSharedByTwoFilesIsReportedOnceAtTheFirstFile(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, map[string]string{
		"go.mod": "module example.com/m\n\ngo 1.22\n",
		"a/a.go": "package a\n\nimport \"example.com/m/gen/api\"\n\nvar V = api.X\n",
		"a/b.go": "package a\n\nimport \"example.com/m/gen/api\"\n\nvar W = api.Y\n",
	})
	code, out, errOut := runIllTyped(t, dir)
	if code != 1 {
		t.Fatalf("exit %d, want 1\n%s\n%s", code, out, errOut)
	}
	if !strings.Contains(out, "a/a.go:3:8: could not import example.com/m/gen/api") || strings.Contains(out, "a/b.go") {
		t.Errorf("want one finding at a/a.go:\n%s", out)
	}
}

func TestABrokenTestFileIsNotTypeCheckedWhenTestsAreExcluded(t *testing.T) {
	dir := illTypedModule(t, map[string]string{
		"gen/gen.go":    "package gen\n\nfunc G() {}\n",
		"user/use.go":   "package user\n",
		"bt/bt.go":      "package bt\n\nimport \"fmt\"\n\nfunc F() { fmt.Printf(\"%d\\n\", \"x\") }\n",
		"bt/bt_test.go": "package bt\n\nvar _ = undefinedT\n",
		".vxlint.yml":   "exclude:\n  - \"**/*_test.go\"\n",
	})
	code, out, errOut := runIllTyped(t, dir)
	if code != 1 || !strings.Contains(out, "bt/bt.go:5") || strings.Contains(out, "typecheck") {
		t.Fatalf("exit %d, want the printf finding and no typecheck line\n%s\n%s", code, out, errOut)
	}
}

func TestACgoHeaderMissingInATransitiveDependencyIsReachedThroughTheImportedPackage(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, map[string]string{
		"go.mod":           "module example.com/m\n\ngo 1.22\n\nrequire example.com/dep v0.0.0\n\nreplace example.com/dep => ./dep\n",
		"ok/ok.go":         "package ok\n\nfunc Missing() {}\n",
		"use/use.go":       "package use\n\nimport \"example.com/dep/mid\"\n\nvar _ = mid.V\n",
		"dep/go.mod":       "module example.com/dep\n\ngo 1.22\n",
		"dep/mid/mid.go":   "package mid\n\nimport \"example.com/dep/leaf\"\n\nvar V = leaf.F\n",
		"dep/leaf/leaf.go": "package leaf\n\n// #include <vxc_missing_header.h>\nimport \"C\"\n\nfunc F() { _ = C.int(1) }\n",
	})
	code, out, errOut := runIllTyped(t, dir)
	if code != 1 {
		t.Fatalf("exit %d, want 1\n%s\n%s", code, out, errOut)
	}
	if !strings.Contains(out, "use/use.go:3:8: could not import example.com/dep/mid") || !strings.Contains(out, "vxc_missing_header.h") {
		t.Errorf("transitive cgo failure not reported:\n%s", out)
	}
	if strings.Contains(out, "Missing") {
		t.Errorf("an unrelated finding leaked:\n%s", out)
	}
}

func TestAPackageWithTestsImportingAFailingCgoDependencyExitsOneNotTwo(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, map[string]string{
		"go.mod":           "module example.com/m\n\ngo 1.22\n\nrequire example.com/dep v0.0.0\n\nreplace example.com/dep => ./dep\n",
		"ok/ok.go":         "package ok\n\nfunc Missing() {}\n",
		"use/use.go":       "package use\n\nimport \"example.com/dep/mid\"\n\nvar V = mid.V\n",
		"use/use_test.go":  "package use\n\nimport \"testing\"\n\nfunc TestV(t *testing.T) { _ = V }\n",
		"dep/go.mod":       "module example.com/dep\n\ngo 1.22\n",
		"dep/mid/mid.go":   "package mid\n\nimport \"example.com/dep/leaf\"\n\nvar V = leaf.F\n",
		"dep/leaf/leaf.go": "package leaf\n\n// #include <vxc_missing_header.h>\nimport \"C\"\n\nfunc F() { _ = C.int(1) }\n",
	})
	code, out, errOut := runIllTyped(t, dir)
	if code != 1 {
		t.Fatalf("exit %d, want 1\n%s\n%s", code, out, errOut)
	}
	if strings.Contains(errOut, "cgo preprocessor returned no files") || strings.Contains(out, "Missing") {
		t.Errorf("want only the typecheck finding:\n%s\n%s", out, errOut)
	}
}

func TestAnImportCycleIsATypecheckFindingAtTheFirstFile(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, map[string]string{
		"go.mod": "module example.com/m\n\ngo 1.22\n",
		"a/a.go": "package a\n\nimport _ \"example.com/m/b\"\n",
		"b/b.go": "package b\n\nimport _ \"example.com/m/a\"\n",
	})
	code, out, errOut := runIllTyped(t, dir)
	if code != 1 {
		t.Fatalf("exit %d, want 1\n%s\n%s", code, out, errOut)
	}
	if !strings.Contains(out, "a/a.go:1: : import cycle not allowed: import stack: [example.com/m/a example.com/m/b example.com/m/a]") {
		t.Errorf("no import cycle finding:\n%s\n%s", out, errOut)
	}
	if strings.Contains(out, "b/b.go") || strings.Contains(errOut, "typechecking error") {
		t.Errorf("the cycle was reported more than once or logged:\n%s\n%s", out, errOut)
	}
}

func brokenCgoModule(t *testing.T, cg string, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	all := map[string]string{
		"go.mod":       "module example.com/m\n\ngo 1.22\n\nrequire example.com/dep v0.0.0\n\nreplace example.com/dep => ./dep\n",
		"ok/ok.go":     "package ok\n\nfunc Missing() {}\n",
		"dep/go.mod":   "module example.com/dep\n\ngo 1.22\n",
		"dep/cg/cg.go": "package cg\n\n// #include \"vxc_missing_header.h\"\nimport \"C\"\n\n" + cg,
	}
	for k, v := range files {
		all[k] = v
	}
	write(t, dir, all)
	return dir
}

func TestABrokenImportIsAFakePackageWithoutFollowOnErrors(t *testing.T) {
	dir := brokenCgoModule(t, "type Kind C.int\n\nconst Level = 1\n", map[string]string{
		"user/u.go":      "package user\n\nimport \"example.com/dep/cg\"\n\nvar N = cg.Level\n",
		"user/u_test.go": "package user\n\nimport (\n\t\"testing\"\n\n\t\"example.com/dep/cg\"\n)\n\nfunc TestKind(t *testing.T) {\n\tif cg.Kind(0x1) != 1 {\n\t\tt.Fail()\n\t}\n}\n",
	})
	code, out, errOut := runIllTyped(t, dir)
	if code != 1 {
		t.Fatalf("exit %d, want 1\n%s\n%s", code, out, errOut)
	}
	if !strings.Contains(out, "user/u.go:3:8: could not import example.com/dep/cg (-: # example.com/dep/cg") {
		t.Errorf("importer line missing:\n%s", out)
	}
	if strings.Contains(out, "cannot convert") || strings.Contains(out, "u_test.go") {
		t.Errorf("a follow-on error of the broken import leaked:\n%s", out)
	}
}

func TestACgoPackageWithABrokenImportReportsItsUnprocessedImportOfC(t *testing.T) {
	dir := brokenCgoModule(t, "const Level = 1\n", map[string]string{
		"user/a.go": "package user\n\nimport \"example.com/dep/cg\"\n\nvar N = cg.Level\n",
		"user/b.go": "package user\n\n// int two(void) { return 2; }\nimport \"C\"\n\nvar M = C.two()\n",
		"user/c.go": "package user\n\n// int three(void) { return 3; }\nimport \"C\"\n\nvar K = C.three()\n",
	})
	code, out, errOut := runIllTyped(t, dir)
	if code != 1 {
		t.Fatalf("exit %d, want 1\n%s\n%s", code, out, errOut)
	}
	if !strings.Contains(out, "user/b.go:4:8: could not import C (cgo preprocessing failed)") || !strings.Contains(out, "user/a.go:3:8: could not import example.com/dep/cg") {
		t.Errorf("want the import of C at the first cgo file and the broken import:\n%s", out)
	}
	if strings.Contains(out, "user/c.go") {
		t.Errorf("the import of C was reported more than once:\n%s", out)
	}
}

func embedModule(t *testing.T) string {
	t.Helper()
	return illTypedModule(t, map[string]string{
		"ok/ok.go":            "package ok\n",
		"gen/gen.go":          "package gen\n\nimport \"embed\"\n\n// FS holds the site.\n//\n//go:embed dist\nvar FS embed.FS\n",
		"gen/dist/index.html": "<p>ok</p>\n",
	})
}

func TestAResolvedEmbedDirectiveStartsNoCompile(t *testing.T) {
	t.Setenv("GOFLAGS", "")
	t.Setenv("GOPROXY", "off")
	calls := recordedCalls(t, "")
	dir := embedModule(t)
	code, out, errOut := runIllTyped(t, dir)
	if code != 0 {
		t.Fatalf("exit %d, want 0\n%s\n%s", code, out, errOut)
	}
	log := strings.Join(calls(), "\n")
	if !strings.Contains(log, "list -e") {
		t.Errorf("the embed pattern was not checked by a listing:\n%s", log)
	}
	if strings.Contains(log, "-export") {
		t.Errorf("a resolved embed pattern compiled packages:\n%s", log)
	}
}

func TestAnEmbedDirectiveTheCompilerRejectsIsReported(t *testing.T) {
	t.Setenv("GOFLAGS", "")
	t.Setenv("GOPROXY", "off")
	const imported = "package m\n\nimport _ \"embed\"\n\n"
	for name, tc := range map[string]struct{ src, want string }{
		"wrong type":        {imported + "//go:embed a.txt\nvar X int\n", "go:embed cannot apply to var of type int"},
		"own string type":   {imported + "type string int\n\n//go:embed a.txt\nvar X string\n", "go:embed cannot apply to var of type string"},
		"no embed import":   {"package m\n\n//go:embed a.txt\nvar X string\n", "go:embed requires import \"embed\""},
		"inside a function": {imported + "func F() string {\n\t//go:embed a.txt\n\tvar x string\n\treturn x\n}\n", "go:embed cannot apply to var inside func"},
		"initializer":       {imported + "//go:embed a.txt\nvar X = \"a\"\n", "go:embed cannot apply to var with initializer"},
		"on a function":     {imported + "//go:embed a.txt\nfunc F() {}\n", "misplaced go:embed directive"},
		"two files":         {imported + "//go:embed a.txt b.txt\nvar X string\n", "invalid go:embed: multiple files for type string"},
		"no match":          {imported + "//go:embed c.txt\nvar X string\n", "pattern c.txt: no matching files found"},
	} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			write(t, dir, map[string]string{"go.mod": "module example.com/m\n\ngo 1.22\n", "m.go": tc.src, "a.txt": "a", "b.txt": "b"})
			code, out, errOut := runIllTyped(t, dir)
			if code != 1 || !strings.Contains(out, tc.want) {
				t.Errorf("exit %d, want 1 and %q\n%s\n%s", code, tc.want, out, errOut)
			}
		})
	}
}

func TestAMissingEmbedYieldsToACompileErrorOfALowerPackageAsInGolangciLint(t *testing.T) {
	t.Setenv("GOFLAGS", "")
	dir := t.TempDir()
	write(t, dir, map[string]string{
		"go.mod": "module example.com/m\n\ngo 1.22\n", "q/a.txt": "a",
		"m.go":   "package m\n\nimport (\n\t_ \"embed\"\n\t_ \"fmt\"\n)\n\n//go:embed missing.txt\nvar X string\n",
		"q/q.go": "package q\n\nimport _ \"embed\"\n\n//go:embed a.txt\nvar X int\n",
	})
	code, out, errOut := runIllTyped(t, dir)
	if code != 1 || !strings.Contains(out, "go:embed cannot apply to var of type int") || strings.Contains(out, "missing.txt") {
		t.Errorf("exit %d, want 1 and only the error of q\n%s\n%s", code, out, errOut)
	}
}

func TestAnEmbedDirectiveStaysInTheCachedFileFacts(t *testing.T) {
	dir := embedModule(t)
	t.Chdir(dir)
	cache := t.TempDir()
	run := func() (int, string) {
		var o, e strings.Builder
		code := app.Tool{Host: typedhost.Host{}}.Main("vxlint", []string{"-delegate=false", "-cache-dir", cache, "-typed", "govet", "./..."}, &o, &e)
		return code, o.String() + e.String()
	}
	if code, out := run(); code != 0 {
		t.Fatalf("exit %d, want 0\n%s", code, out)
	}
	write(t, dir, map[string]string{"gen/one.go": "package gen\n\nimport _ \"embed\"\n\n// One is one.\n//\n//go:embed *.txt\nvar One string\n", "gen/a.txt": "a"})
	if code, out := run(); code != 0 {
		t.Fatalf("exit %d with one match, want 0\n%s", code, out)
	}
	write(t, dir, map[string]string{"gen/b.txt": "b"})
	if code, out := run(); code != 1 || !strings.Contains(out, "multiple files for type string") {
		t.Errorf("exit %d with a second match, want 1 and the compiler error\n%s", code, out)
	}
	if err := os.RemoveAll(filepath.Join(dir, "gen", "dist")); err != nil {
		t.Fatal(err)
	}
	if code, out := run(); code != 1 || !strings.Contains(out, "pattern dist: no matching files found") {
		t.Errorf("exit %d after the embedded files went away, want 1 and the pattern error\n%s", code, out)
	}
}

func TestAMissingEmbedOfALocalDependencyIsReported(t *testing.T) {
	const embeds = "package p\n\nimport _ \"embed\"\n\n//go:embed a.txt\nvar X string\n"
	const root = "package m\n\nimport (\n\t_ \"embed\"\n\n\t_ \"example.com/d\"\n)\n\n//go:embed a.txt\nvar X string\n"
	for name, files := range map[string]map[string]string{
		"workspace": {
			"go.mod": "module example.com/m\n\ngo 1.22\n", "go.work": "go 1.22\n\nuse (\n\t.\n\t./dep\n)\n",
			"dep/go.mod": "module example.com/d\n\ngo 1.22\n", "dep/p.go": embeds,
		},
		"marker in a string": {
			"go.mod": "module example.com/m\n\ngo 1.22\n", "go.work": "go 1.22\n\nuse (\n\t.\n\t./dep\n)\n",
			"dep/go.mod": "module example.com/d\n\ngo 1.22\n", "dep/p.go": embeds,
		},
		"vendor": {
			"go.mod":             "module example.com/m\n\ngo 1.22\n\nrequire example.com/d v0.1.0\n",
			"vendor/modules.txt": "# example.com/d v0.1.0\n## explicit; go 1.22\nexample.com/d\n", "vendor/example.com/d/p.go": embeds,
		},
		"replace": {
			"go.mod":     "module example.com/m\n\ngo 1.22\n\nrequire example.com/d v0.1.0\n\nreplace example.com/d => ./dep\n",
			"dep/go.mod": "module example.com/d\n\ngo 1.22\n", "dep/p.go": embeds,
		},
	} {
		src := root
		if name == "marker in a string" {
			src = "package m\n\nimport _ \"example.com/d\"\n\nconst _ = \"//go:embed\"\n"
		}
		t.Run(name, func(t *testing.T) {
			t.Setenv("GOFLAGS", "")
			t.Setenv("GOPROXY", "off")
			t.Setenv("GOWORK", "")
			dir := t.TempDir()
			write(t, dir, files)
			write(t, dir, map[string]string{"m.go": src, "a.txt": "a"})
			code, out, errOut := runIllTyped(t, dir)
			if code != 1 || !strings.Contains(out, "p.go:5:12: pattern a.txt: no matching files found") {
				t.Errorf("exit %d, want 1 and the missing a.txt of the dependency\n%s\n%s", code, out, errOut)
			}
		})
	}
}

func TestAnInputFileTheGoCommandRejectsIsReportedBesideAnEmbed(t *testing.T) {
	t.Setenv("GOFLAGS", "")
	t.Setenv("GOPROXY", "off")
	t.Setenv("GOWORK", "off")
	const embeds = "package m\n\nimport \"embed\"\n\n//go:embed *\nvar x embed.FS\n\nvar _ = x\n"
	for file, want := range map[string]string{
		"Logo.svg":     "case-insensitive file name collision",
		"+page.svelte": "invalid input file name",
		"[id].js":      "invalid input file name",
		"@x.h":         "invalid input file name",
	} {
		t.Run(file, func(t *testing.T) {
			if file == "Logo.svg" && runtime.GOOS != "linux" {
				t.Skip("the file system folds case")
			}
			dir := t.TempDir()
			write(t, dir, map[string]string{"go.mod": "module example.com/m\n\ngo 1.22\n", "m.go": embeds, "logo.svg": "a"})
			if code, out, errOut := runIllTyped(t, dir); code != 0 {
				t.Fatalf("exit %d, want 0\n%s\n%s", code, out, errOut)
			}
			write(t, dir, map[string]string{file: "b"})
			if code, out, errOut := runIllTyped(t, dir); code != 1 || !strings.Contains(out, want) {
				t.Errorf("exit %d, want 1 and %q\n%s\n%s", code, want, out, errOut)
			}
		})
	}
}
