package app_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

type coverAnswer struct {
	code    int
	cached  int
	lines   []string
	profile string
}

func goCover(t *testing.T, dir string, flags ...string) coverAnswer {
	t.Helper()
	file := filepath.Join(t.TempDir(), "c.out")
	cmd := exec.CommandContext(t.Context(), "go", slices.Concat([]string{"test", "-p=1", "-count=1", "-coverprofile=" + file}, flags, []string{"./..."})...)
	cmd.Dir = dir
	out, err := cmd.Output()
	code := 0
	if err != nil {
		code = 1
	}
	return coverAnswer{code, 0, coverLines(string(out)), readText(t, file)}
}

func ourCover(t *testing.T, dir, cache, build string, flags ...string) coverAnswer {
	t.Helper()
	file := filepath.Join(t.TempDir(), "c.out")
	code, out, errOut := run(t, dir, slices.Concat([]string{"-all", "-build", build, "-vet-engine", "go", "-cache", cache, "./...", "--", "-coverprofile=" + file}, flags)...)
	if strings.Contains(errOut, "running go test") {
		t.Fatalf("fell back to go test: %s", errOut)
	}
	return coverAnswer{code, strings.Count(out, "(cached)"), coverLines(out), readText(t, file)}
}

func readText(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func (a coverAnswer) same(t *testing.T, what string, want coverAnswer, cached int) {
	t.Helper()
	if a.code != want.code || !slices.Equal(a.lines, want.lines) || a.profile != want.profile {
		t.Errorf("%s: code %d, go test %d\nlines   %q\ngo test %q\nprofile\n%s\ngo test\n%s", what, a.code, want.code, a.lines, want.lines, a.profile, want.profile)
	}
	if a.cached != cached {
		t.Errorf("%s: %d packages replayed, want %d", what, a.cached, cached)
	}
}

func TestACoverRunIsReplayedWithTheProfileOfGoTest(t *testing.T) {
	for _, build := range []string{"go", "scheduled"} {
		for _, flags := range [][]string{{"-cover"}, {"-covermode=atomic"}, {"-coverpkg=./..."}, {"-coverpkg=./a,./b", "-covermode=count"}} {
			t.Run(build+" "+strings.Join(flags, " "), func(t *testing.T) {
				dir, cache := coverRepo(t, coverModule), t.TempDir()
				want := goCover(t, dir, flags...)
				ourCover(t, dir, cache, build, flags...).same(t, "first run", want, 0)
				ourCover(t, dir, cache, build, flags...).same(t, "second run", want, 3)
			})
		}
	}
}

func TestAMixedCoverRunKeepsTheProfileOfGoTest(t *testing.T) {
	dir, cache := coverRepo(t, coverModule), t.TempDir()
	ourCover(t, dir, cache, "scheduled")
	write(t, dir, map[string]string{"a/a_test.go": "package a\n\nimport \"testing\"\n\nfunc TestA(t *testing.T) {\n\tif A(-1) != 1 {\n\t\tt.Fatal(\"A\")\n\t}\n}\n"})
	ourCover(t, dir, cache, "scheduled").same(t, "one package edited", goCover(t, dir), 2)
	write(t, dir, map[string]string{"a/a_test.go": "package a\n\nimport \"testing\"\n\nfunc TestA(t *testing.T) {\n\tA(-1)\n\tt.Fatal(\"A\")\n}\n"})
	want := goCover(t, dir)
	if want.code == 0 {
		t.Fatal("go test passed a failing test")
	}
	ourCover(t, dir, cache, "scheduled").same(t, "one package fails", want, 2)
	ourCover(t, dir, cache, "scheduled").same(t, "it fails again", want, 2)
}

func TestACoveredPackageThatATestDoesNotLinkRefreshesItsProfile(t *testing.T) {
	dir, cache := coverRepo(t, coverModule), t.TempDir()
	ourCover(t, dir, cache, "scheduled", "-coverpkg=./...")
	write(t, dir, map[string]string{"d/d.go": "package d\n\nfunc D() int { return 4 }\n\nfunc E(n int) int {\n\tif n > 1 {\n\t\treturn 2\n\t}\n\treturn 1\n}\n"})
	ourCover(t, dir, cache, "scheduled", "-coverpkg=./...").same(t, "d edited", goCover(t, dir, "-coverpkg=./..."), 0)
}

func TestAnotherWordingOfTheCoveredPackagesIsPrintedAsGoTestDoes(t *testing.T) {
	dir, cache := coverRepo(t, coverModule), t.TempDir()
	for _, pattern := range []string{"-coverpkg=./...", "-coverpkg=example.com/m/..."} {
		ourCover(t, dir, cache, "scheduled", pattern).same(t, pattern, goCover(t, dir, pattern), 0)
	}
}

func TestAProfileIsAskedForAfterARunWithoutOne(t *testing.T) {
	dir, cache := coverRepo(t, coverModule), t.TempDir()
	if code, _, errOut := run(t, dir, "-all", "-vet-engine", "go", "-cache", cache, "./...", "--", "-cover"); code != 0 {
		t.Fatal(errOut)
	}
	want := goCover(t, dir)
	ourCover(t, dir, cache, "go").same(t, "no part was kept", want, 0)
	code, out, errOut := run(t, dir, "-all", "-vet-engine", "go", "-cache", cache, "./...", "--", "-cover")
	if code != 0 || strings.Count(out, "(cached)") != 3 || !slices.Equal(coverLines(out), want.lines) {
		t.Fatalf("without a profile: code %d out %q err %q", code, out, errOut)
	}
}
