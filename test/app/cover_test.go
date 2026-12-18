package app_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

var coverModule = map[string]string{
	"go.mod":      "module example.com/m\n\ngo 1.22\n",
	"a/a.go":      "package a\n\nfunc A(n int) int {\n\tif n > 0 {\n\t\treturn n\n\t}\n\treturn -n\n}\n",
	"a/a_test.go": "package a\n\nimport \"testing\"\n\nfunc TestA(t *testing.T) {\n\tif A(1) != 1 {\n\t\tt.Fatal(\"A\")\n\t}\n}\n",
	"b/b.go":      "package b\n\nimport \"example.com/m/a\"\n\nfunc B() int { return a.A(2) }\n\nfunc C() int { return 3 }\n",
	"b/b_test.go": "package b\n\nimport \"testing\"\n\nfunc TestB(t *testing.T) {\n\tif B() != 2 {\n\t\tt.Fatal(\"B\")\n\t}\n}\n",
	"d/d.go":      "package d\n\nfunc D() int { return 4 }\n",
	"d/d_test.go": "package d_test\n\nimport (\n\t\"testing\"\n\n\t\"example.com/m/d\"\n)\n\nfunc TestD(t *testing.T) {\n\tif d.D() != 4 {\n\t\tt.Fatal(\"D\")\n\t}\n}\n",
}

func coverRepo(t *testing.T, files map[string]string) string {
	t.Helper()
	env(t)
	dir := t.TempDir()
	write(t, dir, files)
	git(t, dir, "init", "-q", "-b", "main")
	git(t, dir, "add", ".")
	git(t, dir, "commit", "-q", "-m", "base")
	return dir
}

func coverLines(out string) []string {
	var got []string
	for _, l := range strings.Split(out, "\n") {
		if i := strings.Index(l, "coverage:"); i >= 0 {
			got = append(got, l[i:])
		}
	}
	slices.Sort(got)
	return got
}

func profileParts(t *testing.T, path string) (mode string, blocks []string) {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSuffix(string(b), "\n"), "\n")
	slices.Sort(lines[1:])
	return lines[0], lines[1:]
}

func coverFunc(t *testing.T, dir, profile string) string {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), "go", "tool", "cover", "-func="+profile)
	cmd.Dir = dir
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("go tool cover: %v", err)
	}
	return string(out)
}

func TestNativeCoverReportsAndProfilesLikeGoTest(t *testing.T) {
	cases := [][]string{
		{"-cover"},
		{"-covermode=count"},
		{"-covermode=atomic"},
		{"-race", "-cover"},
		{"-coverpkg=./..."},
		{"-coverpkg=./...", "-covermode=atomic"},
		{"-coverpkg=./a,./b", "-covermode=count"},
		{"-coverpkg=example.com/m/a"},
	}
	for _, flags := range cases {
		t.Run(strings.Join(flags, " "), func(t *testing.T) {
			dir := coverRepo(t, coverModule)
			want, got := filepath.Join(t.TempDir(), "go.out"), filepath.Join(t.TempDir(), "vxtest.out")
			oracle := exec.CommandContext(t.Context(), "go", slices.Concat([]string{"test", "-count=1"}, flags, []string{"-coverprofile=" + want, "./..."})...)
			oracle.Dir = dir
			wantOut, err := oracle.Output()
			if err != nil {
				t.Fatalf("go test: %v\n%s", err, wantOut)
			}
			code, gotOut, errOut := run(t, dir, slices.Concat([]string{"-all", "-build", "native", "-cache", t.TempDir(), "./...", "--", "-count=1"}, flags, []string{"-coverprofile=" + got})...)
			if byGo := strings.HasPrefix(flags[0], "-coverpkg"); code != 0 || strings.Contains(errOut, "running go test") != byGo {
				t.Fatalf("code %d, left to go test, want %v: %q", code, byGo, errOut)
			}
			if w, g := coverLines(string(wantOut)), coverLines(gotOut); !slices.Equal(w, g) || len(w) == 0 {
				t.Fatalf("coverage lines\ngo test: %q\nvxtest:  %q", w, g)
			}
			wm, wb := profileParts(t, want)
			gm, gb := profileParts(t, got)
			if wm != gm || !slices.Equal(wb, gb) {
				t.Fatalf("profile\ngo test: %s %q\nvxtest:  %s %q", wm, wb, gm, gb)
			}
			if w, g := coverFunc(t, dir, want), coverFunc(t, dir, got); w != g {
				t.Fatalf("go tool cover -func\ngo test:\n%s\nvxtest:\n%s", w, g)
			}
		})
	}
}

func TestCoverProfileOfAFailingPackageStillKeepsItsBlocks(t *testing.T) {
	files := cloneFiles(coverModule)
	files["a/a_test.go"] = "package a\n\nimport \"testing\"\n\nfunc TestA(t *testing.T) {\n\tA(-1)\n\tt.Fatal(\"A\")\n}\n"
	dir := coverRepo(t, files)
	want, got := filepath.Join(t.TempDir(), "go.out"), filepath.Join(t.TempDir(), "vxtest.out")
	oracle := exec.CommandContext(t.Context(), "go", "test", "-count=1", "-covermode=count", "-coverprofile="+want, "./...")
	oracle.Dir = dir
	_, _ = oracle.Output()
	code, _, _ := run(t, dir, "-all", "-build", "native", "-cache", t.TempDir(), "./...", "--", "-count=1", "-covermode=count", "-coverprofile="+got)
	if code != 1 {
		t.Fatalf("code %d", code)
	}
	wm, wb := profileParts(t, want)
	gm, gb := profileParts(t, got)
	if wm != gm || !slices.Equal(wb, gb) {
		t.Fatalf("profile\ngo test: %s %q\nvxtest:  %s %q", wm, wb, gm, gb)
	}
}

func TestCoverProfileKeepsTheOtherPackagesWhenOneDoesNotBuild(t *testing.T) {
	broken := map[string]map[string]string{
		"its code":      {"a/a.go": "package a\n\nfunc A(n int) int { return missing }\n"},
		"its test file": {"a/a_test.go": "package a\n\nimport \"testing\"\n\nfunc TestA(t *testing.T) { missing() }\n"},
	}
	for _, build := range []string{"go", "scheduled"} {
		for what, files := range broken {
			for _, flags := range [][]string{{"-cover"}, {"-covermode=atomic"}} {
				t.Run(build+" "+what+" "+flags[0], func(t *testing.T) {
					dir, cache := coverRepo(t, coverModule), t.TempDir()
					write(t, dir, files)
					want, got := filepath.Join(t.TempDir(), "go.out"), filepath.Join(t.TempDir(), "vxtest.out")
					oracle := exec.CommandContext(t.Context(), "go", slices.Concat([]string{"test", "-count=1", "-coverprofile=" + want, "./..."}, flags)...)
					oracle.Dir = dir
					if _, err := oracle.Output(); err == nil {
						t.Fatal("go test passed a package that does not build")
					}
					wm, wb := profileParts(t, want)
					if len(wb) == 0 {
						t.Fatal("go test kept no block")
					}
					for _, run2 := range []string{"first run", "second run"} {
						code, out, errOut := run(t, dir, slices.Concat([]string{"-all", "-build", build, "-cache", cache, "./...", "--", "-coverprofile=" + got}, flags)...)
						if gm, gb := profileParts(t, got); code != 1 || wm != gm || !slices.Equal(wb, gb) {
							t.Errorf("%s: code %d\nprofile\n%q\ngo test\n%q\nout %s\nerr %s", run2, code, gb, wb, out, errOut)
						}
					}
				})
			}
		}
	}
}

func TestCoverWithAPackageWithoutTestsFallsBackToGoTest(t *testing.T) {
	files := cloneFiles(coverModule)
	files["e/e.go"] = "package e\n\nfunc E() int { return 5 }\n"
	dir := coverRepo(t, files)
	want, got := filepath.Join(t.TempDir(), "go.out"), filepath.Join(t.TempDir(), "vxtest.out")
	oracle := exec.CommandContext(t.Context(), "go", "test", "-count=1", "-cover", "-coverprofile="+want, "./...")
	oracle.Dir = dir
	wantOut, err := oracle.Output()
	if err != nil {
		t.Fatalf("go test: %v", err)
	}
	code, gotOut, errOut := run(t, dir, "-all", "-build", "native", "-cache", t.TempDir(), "./...", "--", "-count=1", "-cover", "-coverprofile="+got)
	if code != 0 || !strings.Contains(errOut, "without test files") {
		t.Fatalf("code %d err %q", code, errOut)
	}
	if w, g := coverLines(string(wantOut)), coverLines(gotOut); !slices.Equal(w, g) {
		t.Fatalf("coverage lines\ngo test: %q\nvxtest:  %q", w, g)
	}
	if w, g := coverFunc(t, dir, want), coverFunc(t, dir, got); w != g {
		t.Fatalf("go tool cover -func\ngo test:\n%s\nvxtest:\n%s", w, g)
	}
}

func TestCoverModeCountWithRaceIsLeftToGoTest(t *testing.T) {
	dir := coverRepo(t, coverModule)
	code, _, errOut := run(t, dir, "-all", "-build", "native", "-cache", t.TempDir(), "./...", "--", "-count=1", "-race", "-covermode=count")
	if code == 0 || !strings.Contains(errOut, "does not support") {
		t.Fatalf("code %d err %q", code, errOut)
	}
}

func TestCoverWithRaceInGoflagsProfilesLikeGoTest(t *testing.T) {
	files := cloneFiles(coverModule)
	files["g/g.go"] = "package g\n\nimport \"C\"\n\nfunc G() int { return int(C.int(5)) }\n"
	files["g/g_test.go"] = "package g\n\nimport \"testing\"\n\nfunc TestG(t *testing.T) {\n\tif G() != 5 {\n\t\tt.Fatal(\"G\")\n\t}\n}\n"
	for _, c := range []struct{ goflags, line string }{{"-race -cover", ""}, {"-race", "-cover"}, {"-cover", "-race"}, {"-race -covermode=count", ""}, {"-race", "-race=false -cover"}} {
		for _, build := range []string{"scheduled", "native", "go"} {
			t.Run(c.goflags+" and "+c.line+", "+build, func(t *testing.T) {
				dir := coverRepo(t, files)
				t.Setenv("GOFLAGS", c.goflags)
				want, got := filepath.Join(t.TempDir(), "go.out"), filepath.Join(t.TempDir(), "vxtest.out")
				oracle := exec.CommandContext(t.Context(), "go", slices.Concat([]string{"test", "-count=1"}, strings.Fields(c.line), []string{"-coverprofile=" + want, "./..."})...)
				oracle.Dir = dir
				wantOut, err := oracle.Output()
				code, gotOut, errOut := run(t, dir, slices.Concat([]string{"-all", "-build", build, "-cache", t.TempDir(), "./...", "--", "-count=1"}, strings.Fields(c.line), []string{"-coverprofile=" + got})...)
				if (err == nil) != (code == 0) {
					t.Fatalf("go test: %v, vxtest: code %d\n%s\n%s", err, code, gotOut, errOut)
				}
				if err != nil {
					return
				}
				if w, g := coverLines(string(wantOut)), coverLines(gotOut); !slices.Equal(w, g) || len(w) == 0 {
					t.Fatalf("coverage lines\ngo test: %q\nvxtest:  %q", w, g)
				}
				wm, wb := profileParts(t, want)
				gm, gb := profileParts(t, got)
				if wm != gm || !slices.Equal(wb, gb) {
					t.Fatalf("profile\ngo test: %s %q\nvxtest:  %s %q", wm, wb, gm, gb)
				}
			})
		}
	}
}

func cloneFiles(m map[string]string) map[string]string {
	out := make(map[string]string, len(m))
	for k, v := range m {
		out[k] = v
	}
	return out
}

func TestCoverRunAfterAPlainRunOfTheSameSourcesDoesNotReuseTheKeptBinary(t *testing.T) {
	dir := coverRepo(t, coverModule)
	cache := t.TempDir()
	if code, _, errOut := run(t, dir, "-all", "-build", "native", "-cache", cache, "./...", "--", "-count=1"); code != 0 {
		t.Fatalf("plain run: code %d err %q", code, errOut)
	}
	profile := filepath.Join(t.TempDir(), "vxtest.out")
	code, out, errOut := run(t, dir, "-all", "-build", "native", "-cache", cache, "./...", "--", "-count=1", "-covermode=atomic", "-coverprofile="+profile)
	if code != 0 || strings.Contains(out, "not built with coverage") || strings.Contains(errOut, "not built with coverage") {
		t.Fatalf("cover run after a plain one: code %d out %q err %q", code, out, errOut)
	}
	if mode, blocks := profileParts(t, profile); mode != "mode: atomic" || len(blocks) == 0 {
		t.Fatalf("profile %q %q", mode, blocks)
	}
	if code, _, errOut := run(t, dir, "-all", "-build", "native", "-cache", cache, "./...", "--", "-count=1"); code != 0 || strings.Contains(errOut, "coverage") {
		t.Fatalf("plain run after a cover one: code %d err %q", code, errOut)
	}
}

func TestSecondIdenticalCoverRunLinksAndCompilesNothing(t *testing.T) {
	for _, flags := range [][]string{{"-cover"}, {"-covermode=atomic"}} {
		dir := coverRepo(t, coverModule)
		cache := t.TempDir()
		args := append([]string{"-all", "-build", "native", "-cache", cache, "./...", "--", "-count=1"}, flags...)
		if code, _, errOut := run(t, dir, args...); code != 0 {
			t.Fatalf("%v first run: code %d err %q", flags, code, errOut)
		}
		code, out, errOut := run(t, dir, args...)
		if code != 0 || !linkedNothing.MatchString(errOut) || strings.Contains(errOut, "compile ") && !strings.Contains(errOut, "compile 0.0s") {
			t.Fatalf("%v second run must reuse every kept binary: code %d out %q err %q", flags, code, out, errOut)
		}
		if lines := coverLines(out); len(lines) == 0 {
			t.Fatalf("%v second run lost the coverage lines: %q", flags, out)
		}
	}
}

func TestACoverRunWithAnotherModeOrSelectionDoesNotReuseTheKeptBinary(t *testing.T) {
	dir := coverRepo(t, coverModule)
	cache := t.TempDir()
	base := []string{"-all", "-build", "native", "-cache", cache, "./...", "--", "-count=1"}
	for _, flags := range [][]string{{"-cover"}, {"-covermode=atomic"}, {"-coverpkg=./..."}, {"-cover"}} {
		profile := filepath.Join(t.TempDir(), "p.out")
		code, out, errOut := run(t, dir, append(append([]string{}, base...), append(flags, "-coverprofile="+profile)...)...)
		if code != 0 || strings.Contains(out+errOut, "not built with coverage") {
			t.Fatalf("%v: code %d out %q err %q", flags, code, out, errOut)
		}
		mode, blocks := profileParts(t, profile)
		want := "set"
		if flags[0] == "-covermode=atomic" {
			want = "atomic"
		}
		if mode != "mode: "+want || len(blocks) == 0 {
			t.Fatalf("%v: mode %q blocks %d", flags, mode, len(blocks))
		}
	}
}
