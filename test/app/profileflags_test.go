package app_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

var benchModule = map[string]string{
	"go.mod":      "module example.com/m\n\ngo 1.24\n",
	"a/a.go":      "package a\n\nfunc Add(a, b int) int { return a + b }\n",
	"b/b.go":      "package b\n",
	"b/b_test.go": "package b\n\nimport \"testing\"\n\nfunc TestB(t *testing.T) {}\n",
	"a/a_test.go": `package a

import "testing"

func TestAdd(t *testing.T) {
	if Add(1, 2) != 3 {
		t.Fatal("add")
	}
}

func BenchmarkAdd(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_ = Add(1, i)
	}
}

func FuzzAdd(f *testing.F) {
	f.Add(1, 2)
	f.Fuzz(func(t *testing.T, x, y int) {
		if Add(x, y) != x+y {
			t.Fatal("add")
		}
	})
}
`,
}

var benchNoise = regexp.MustCompile(`[0-9.]+ ns/op|[0-9]+ B/op|[0-9]+ allocs/op|cpu: .*|-[0-9]+\s|[0-9.]+s\b|[ \t]+`)

func normalizeBench(s string) string {
	var keep []string
	for _, l := range strings.Split(s, "\n") {
		if strings.HasPrefix(l, "vxtest:") || strings.HasPrefix(l, "fuzz:") {
			continue
		}
		keep = append(keep, benchNoise.ReplaceAllString(l, " "))
	}
	return strings.Join(keep, "\n")
}

func goTestOut(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("go", append([]string{"test"}, args...)...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("go test %v: %v\n%s", args, err, out)
	}
	return string(out)
}

func TestBenchOutputMatchesGoTestExceptTimings(t *testing.T) {
	dir := coverRepo(t, benchModule)
	for _, flags := range [][]string{
		{"-count=1", "-run=^$", "-bench=.", "-benchtime=3x", "-benchmem"},
		{"-count=1", "-bench=Add", "-benchtime=2x"},
		{"-count=1", "-v", "-bench=Add", "-benchtime=2x"},
	} {
		want := goTestOut(t, dir, append(append([]string{}, flags...), "./a")...)
		_, got, errOut := run(t, dir, append([]string{"-all", "-build", "native", "-cache", t.TempDir(), "./a", "--"}, flags...)...)
		if normalizeBench(got) != normalizeBench(want) {
			t.Fatalf("flags %v\nvxtest:\n%s\ngo test:\n%s\nerr %q", flags, got, want, errOut)
		}
	}
}

func TestProfileFlagsWriteParsableFilesNextToTheKeptTestBinary(t *testing.T) {
	for _, name := range []string{"cpuprofile", "memprofile", "blockprofile", "mutexprofile"} {
		dir := coverRepo(t, benchModule)
		file := name[:len(name)-len("profile")] + ".prof"
		code, _, errOut := run(t, dir, "-all", "-build", "native", "-cache", t.TempDir(), "./a", "--", "-count=1", "-bench=Add", "-benchtime=200000x", "-"+name+"="+file)
		if code != 0 {
			t.Fatalf("%s: code %d err %q", name, code, errOut)
		}
		for _, f := range []string{file, "a.test"} {
			if _, err := os.Stat(filepath.Join(dir, f)); err != nil {
				t.Fatalf("%s: %v", name, err)
			}
		}
		top := exec.Command("go", "tool", "pprof", "-top", filepath.Join(dir, file))
		if out, err := top.CombinedOutput(); err != nil {
			t.Fatalf("%s: pprof: %v\n%s", name, err, out)
		}
	}
}

func TestTraceFileIsWrittenWithoutAKeptTestBinary(t *testing.T) {
	dir := coverRepo(t, benchModule)
	code, _, errOut := run(t, dir, "-all", "-build", "native", "-cache", t.TempDir(), "./a", "--", "-count=1", "-trace=t.out")
	if code != 0 {
		t.Fatalf("code %d err %q", code, errOut)
	}
	if fi, err := os.Stat(filepath.Join(dir, "t.out")); err != nil || fi.Size() == 0 {
		t.Fatalf("trace %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "a.test")); err == nil {
		t.Fatal("trace kept a test binary")
	}
}

func TestProfileFlagWithSeveralPackagesKeepsGoTestsError(t *testing.T) {
	dir := coverRepo(t, benchModule)
	code, _, errOut := run(t, dir, "-all", "-build", "native", "-cache", t.TempDir(), "./...", "--", "-count=1", "-cpuprofile=c.prof")
	if code == 0 || !strings.Contains(errOut, "cannot use -cpuprofile flag with multiple packages") {
		t.Fatalf("code %d err %q", code, errOut)
	}
}

func TestFuzzRunsTheSeedCorpusAndFuzzesNatively(t *testing.T) {
	dir := coverRepo(t, benchModule)
	code, out, errOut := run(t, dir, "-all", "-build", "native", "-cache", t.TempDir(), "./a", "--", "-count=1", "-run=^$", "-fuzz=FuzzAdd", "-fuzztime=50x")
	if code != 0 || !strings.Contains(out, "ok  \texample.com/m/a") || strings.Contains(out, "% of statements") {
		t.Fatalf("code %d out %q err %q", code, out, errOut)
	}
}

func TestBenchFlagsAreNotCachedAndInvalidValuesFailLikeGoTest(t *testing.T) {
	dir := coverRepo(t, benchModule)
	cache := t.TempDir()
	for i := 0; i < 2; i++ {
		code, out, errOut := run(t, dir, "-all", "-build", "native", "-cache", cache, "./a", "--", "-bench=Add", "-benchtime=2x")
		if code != 0 || strings.Contains(out, "(cached)") {
			t.Fatalf("run %d: code %d out %q err %q", i, code, out, errOut)
		}
	}
	if code, _, _ := run(t, dir, "-all", "-build", "native", "-cache", cache, "./a", "--", "-bench=Add", "-benchtime=0x"); code == 0 {
		t.Fatal("benchtime=0x accepted")
	}
}
