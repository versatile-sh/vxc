package app_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func goCalls(t *testing.T) func() string {
	t.Helper()
	real, err := exec.LookPath("go")
	if err != nil {
		t.Fatal("go is required: ", err)
	}
	shim, log := t.TempDir(), filepath.Join(t.TempDir(), "go.log")
	if err := os.WriteFile(filepath.Join(shim, "go"), []byte("#!/bin/sh\necho \"$@\" >> "+log+"\nexec "+real+" \"$@\"\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", shim+string(os.PathListSeparator)+os.Getenv("PATH"))
	return func() string {
		calls, err := os.ReadFile(log)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.Truncate(log, 0); err != nil {
			t.Fatal(err)
		}
		return string(calls)
	}
}

func timesBuilt(calls, pkg string) int {
	n := 0
	for line := range strings.Lines(calls) {
		if strings.HasPrefix(line, "test -c ") && slices.Contains(strings.Fields(line), pkg) {
			n++
		}
	}
	return n
}

func TestTheVerdictOfAPackageWithoutTestFilesIsRememberedUntilSomethingItDependsOnChanges(t *testing.T) {
	files := map[string]string{
		"go.mod":      "module example.com/p\n\ngo 1.22\n",
		"a/a.go":      "package a\n",
		"a/a_test.go": "package a\n\nimport \"testing\"\n\nfunc TestA(t *testing.T) {}\n",
		"log/l.go":    "package log\n\nimport \"fmt\"\n\nfunc Print(f string, a ...any) { fmt.Println(f, a) }\n",
		"bare/b.go":   "package bare\n\nimport \"example.com/p/log\"\n\nfunc B() { log.Print(\"%d\", \"x\") }\n",
	}
	const bare = "example.com/p/bare"
	cases := []struct {
		name, file, body string
		flags            []string
		code             int
	}{
		{name: "nothing"},
		{name: "the package", file: "bare/b.go", body: "package bare\n\nimport \"fmt\"\n\nfunc B() { fmt.Printf(\"%d\", \"x\") }\n", code: 1},
		{name: "a dependency becomes a print wrapper", file: "log/l.go", body: "package log\n\nimport \"fmt\"\n\nfunc Print(f string, a ...any) { fmt.Printf(f, a...) }\n", code: 1},
		{name: "a dependency does not compile", file: "log/l.go", body: "package log\n\nfunc Print(f string, a ...any) { undefined() }\n", code: 1},
		{name: "other analyzers", flags: []string{"-vet=bool"}},
	}
	for _, mode := range []string{"go", "native", "scheduled"} {
		for _, c := range cases {
			t.Run(mode+"/"+c.name, func(t *testing.T) {
				dir := coverRepo(t, files)
				freshVxtestCaches(t)
				calls := goCalls(t)
				asksGo := mode != "scheduled"
				args := []string{"-all", "-no-tui", "-vet-engine", "go", "-build", mode, "-cache", t.TempDir(), "./...", "--"}
				if code, out, errOut := run(t, dir, args...); code != 0 || (timesBuilt(calls(), bare) > 0) != asksGo {
					t.Fatalf("the first run must pass and ask go only outside the scheduled build: code %d\n%s%s", code, out, errOut)
				}
				if code, out, errOut := run(t, dir, args...); code != 0 || timesBuilt(calls(), bare) > 0 || !strings.Contains(out, "?   \texample.com/p/bare\t[no test files]") {
					t.Fatalf("the repeated run must answer from the cache: code %d\n%s%s", code, out, errOut)
				}
				if c.file != "" {
					write(t, dir, map[string]string{c.file: c.body})
				}
				wantCode, want := goTest(t, dir, append(slices.Clone(c.flags), "./...")...)
				if wantCode != c.code {
					t.Fatalf("go test exits %d, the case expects %d:\n%s", wantCode, c.code, want)
				}
				_ = calls()
				for _, round := range []string{"first", "repeated"} {
					code, out, errOut := run(t, dir, append(slices.Clone(args), c.flags...)...)
					if got := verdictLines(t, out+errOut, false); code != wantCode || !slices.Equal(got, verdictLines(t, want, false)) {
						t.Errorf("%s run after the change: exit %d, go test exits %d\nvxtest:\n%s\ngo test:\n%s", round, code, wantCode, strings.Join(got, "\n"), want)
					}
				}
				if asked := timesBuilt(calls(), bare); c.code != 0 && asked != 2 {
					t.Errorf("go was asked %d times, a failure must never be remembered", asked)
				}
				if c.file == "" && c.flags == nil {
					if code, _, _ := run(t, dir, append(slices.Clone(args), "-count=1")...); code != 0 || timesBuilt(calls(), bare) > 0 {
						t.Errorf("-count=1 runs the tests again, go test does not vet again either: exit %d", code)
					}
				}
			})
		}
	}
}

func TestTheVerdictOfAPackageWithoutTestFilesStaysWithTheBuildAndTheAnalyzersThatGaveIt(t *testing.T) {
	files := map[string]string{
		"go.mod":      "module example.com/p\n\ngo 1.22\n",
		"a/a.go":      "package a\n",
		"a/a_test.go": "package a\n\nimport \"testing\"\n\nfunc TestA(t *testing.T) {}\n",
		"bare/b.go":   "package bare\n\nimport \"fmt\"\n\nfunc B() { fmt.Printf(\"%d\", \"x\") }\n",
	}
	dir := coverRepo(t, files)
	freshVxtestCaches(t)
	calls, cache := goCalls(t), t.TempDir()
	try := func(mode string, flags ...string) (int, bool) {
		code, _, _ := run(t, dir, append([]string{"-all", "-no-tui", "-vet-engine", "go", "-build", mode, "-cache", cache, "./...", "--"}, flags...)...)
		return code, timesBuilt(calls(), "example.com/p/bare") > 0
	}
	if code, asked := try("go", "-vet=off"); code != 0 || !asked {
		t.Fatalf("without vet the package passes: exit %d, go asked %v", code, asked)
	}
	for _, c := range []struct {
		mode  string
		flags []string
		code  int
		asks  bool
	}{
		{"go", []string{"-vet=off"}, 0, false},
		{"native", []string{"-vet=off"}, 0, true},
		{"go", []string{"-vet=bool"}, 0, true},
		{"go", nil, 1, true},
		{"native", nil, 1, true},
		{"scheduled", nil, 1, true},
		{"go", []string{"-vet=printf"}, 1, true},
	} {
		if code, asked := try(c.mode, c.flags...); code != c.code || asked != c.asks {
			t.Errorf("-build %s %v: exit %d, go asked %v, want %d, %v", c.mode, c.flags, code, asked, c.code, c.asks)
		}
	}
}

func TestAFileThatBuildTagsExcludeEndsTheRememberedVerdictOfAPackageWithoutTestFiles(t *testing.T) {
	for _, mode := range []string{"go", "native", "scheduled"} {
		t.Run(mode, func(t *testing.T) {
			dir := coverRepo(t, map[string]string{"go.mod": "module example.com/p\n\ngo 1.22\n", "bare/b.go": "package bare\n\nvar Mode = \"" + mode + "\"\n"})
			freshVxtestCaches(t)
			calls, args := goCalls(t), []string{"-all", "-no-tui", "-vet-engine", "go", "-build", mode, "-cache", t.TempDir(), "./..."}
			for range 2 {
				if code, out, errOut := run(t, dir, args...); code != 0 {
					t.Fatalf("exit %d\n%s%s", code, out, errOut)
				}
			}
			if strings.Count(calls(), "test -c -json") > 1 {
				t.Fatal("the verdict was not remembered")
			}
			write(t, dir, map[string]string{"bare/never.go": "//go:build never\n// +build other\n\npackage bare\n"})
			if _, out, errOut := run(t, dir, args...); !strings.Contains(calls(), "test -c -json") {
				t.Fatalf("go was not asked again\n%s%s", out, errOut)
			}
		})
	}
}

func TestTheVerdictOfTheVxlintEngineOnAPackageWithoutTestFilesNeverAnswersForGoVet(t *testing.T) {
	exe, err := vxlintBinary()
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("VXTEST_VXLINT", exe)
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	dir := coverRepo(t, map[string]string{"go.mod": "module example.com/p\n\ngo 1.22\n", "bare/b.go": "package bare\n"})
	freshVxtestCaches(t)
	calls, cache := goCalls(t), t.TempDir()
	vetted := func(engine string) bool {
		if code, out, errOut := run(t, dir, "-all", "-no-tui", "-build", "go", "-vet-engine", engine, "-cache", cache, "./..."); code != 0 {
			t.Fatalf("-vet-engine %s: exit %d\n%s%s", engine, code, out, errOut)
		}
		for line := range strings.Lines(calls()) {
			if strings.HasPrefix(line, "test -c -json") && !strings.Contains(line, "-vet=off") {
				return true
			}
		}
		return false
	}
	for _, c := range []struct {
		engine string
		want   bool
	}{{"vxlint", false}, {"go", true}, {"go", false}, {"vxlint", false}} {
		if got := vetted(c.engine); got != c.want {
			t.Errorf("-vet-engine %s: go vetted the package %v, want %v", c.engine, got, c.want)
		}
	}
}

func TestTheVerdictOfTheVxlintEngineOnAPackageWithoutTestFilesIsRemembered(t *testing.T) {
	exe, err := vxlintBinary()
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("VXTEST_VXLINT", exe)
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	dir := coverRepo(t, map[string]string{"go.mod": "module example.com/p\n\ngo 1.22\n", "bare/b.go": "package bare\n"})
	freshVxtestCaches(t)
	calls, cache := goCalls(t), t.TempDir()
	built := func() bool {
		if code, out, errOut := run(t, dir, "-all", "-no-tui", "-build", "go", "-vet-engine", "vxlint", "-cache", cache, "./..."); code != 0 {
			t.Fatalf("exit %d\n%s%s", code, out, errOut)
		}
		return strings.Contains(calls(), "test -c -json")
	}
	if !built() {
		t.Error("the first run did not build the package")
	}
	if built() {
		t.Error("the repeated run built and vetted the package again")
	}
	write(t, dir, map[string]string{"bare/b.go": "package bare\n\nimport \"fmt\"\n\nfunc B() { fmt.Printf(\"%d\", \"x\") }\n"})
	if code, out, _ := run(t, dir, "-all", "-no-tui", "-build", "go", "-vet-engine", "vxlint", "-cache", cache, "./..."); code != 1 || !strings.Contains(out, "FAIL\texample.com/p/bare [build failed]") {
		t.Errorf("exit %d after an edit vet reports\n%s", code, out)
	}
}
