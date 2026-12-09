package app_test

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

const (
	benchFile = "package a\n\nimport \"testing\"\n\nfunc BenchmarkA(b *testing.B) {\n\tfor i := 0; i < b.N; i++ {\n\t\t_ = A()\n\t}\n}\n"
	fuzzFile  = "package f\n\nimport \"testing\"\n\nfunc FuzzF(f *testing.F) {\n\tf.Add(0)\n\tf.Fuzz(func(t *testing.T, n int) {\n\t\tif n != 0 {\n\t\t\tt.Fatal(\"n\")\n\t\t}\n\t})\n}\n"
)

var splitBenchmark = regexp.MustCompile(`"Output":"BenchmarkA(-[0-9]+)? *\\t"`)

var measureNoise = []struct {
	re   *regexp.Regexp
	repl string
}{
	{regexp.MustCompile(`[0-9]+(\.[0-9]+)?`), `N`},
	{regexp.MustCompile(`\s+`), ` `},
}

func normalizeMeasure(out string) []string {
	return normalizeMeasureEvents(mergeBenchmarkNames(out))
}

func normalizeMeasureEvents(out string) []string {
	var got []string
	for line := range strings.SplitSeq(out, "\n") {
		for _, n := range measureNoise {
			line = n.re.ReplaceAllString(line, n.repl)
		}
		if line = strings.TrimSpace(line); line != "" {
			got = append(got, line)
		}
	}
	slices.Sort(got)
	return got
}

func goTestFull(t *testing.T, dir string, args ...string) (int, string, string) {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), "go", append([]string{"test"}, args...)...)
	cmd.Dir = dir
	var errOut strings.Builder
	cmd.Stderr = &errOut
	out, err := cmd.Output()
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		return exit.ExitCode(), string(out), errOut.String()
	}
	if err != nil {
		t.Fatal(err)
	}
	return 0, string(out), errOut.String()
}

func untracked(t *testing.T, dir string) []string {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), "git", "status", "--porcelain", "--untracked-files=all")
	cmd.Dir = dir
	out, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}
	var files []string
	for line := range strings.SplitSeq(strings.TrimSpace(string(out)), "\n") {
		if line != "" {
			files = append(files, strings.TrimPrefix(line, "?? "))
		}
	}
	slices.Sort(files)
	return files
}

func committed(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := repo(t)
	write(t, dir, files)
	git(t, dir, "add", ".")
	git(t, dir, "commit", "-q", "--allow-empty", "-m", "case")
	return dir
}

func goSpy(t *testing.T) string {
	t.Helper()
	real, err := exec.LookPath("go")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	calls := filepath.Join(dir, "calls")
	script := "#!/bin/sh\nprintf '%s\\n' \"$*\" >> '" + calls + "'\nexec '" + real + "' \"$@\"\n"
	if err := os.WriteFile(filepath.Join(dir, "go"), []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	return calls
}

func goTestRuns(t *testing.T, calls string) []string {
	runs, _ := goTestCalls(t, calls)
	return runs
}

func goTestCalls(t *testing.T, calls string) (runs, compiles []string) {
	t.Helper()
	b, err := os.ReadFile(calls)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		t.Fatal(err)
	}
	for line := range strings.SplitSeq(string(b), "\n") {
		f := strings.Fields(line)
		for len(f) > 1 && f[0] == "-C" {
			f = f[2:]
		}
		switch {
		case len(f) == 0 || f[0] != "test":
		case slices.Contains(f, "-c"):
			compiles = append(compiles, line)
		default:
			runs = append(runs, line)
		}
	}
	return runs, compiles
}

type measureRow struct {
	name    string
	files   map[string]string
	vxArgs  []string
	goArgs  []string
	env     string
	goenv   string
	measure bool
	split   bool
}

var measureRows = []measureRow{
	{
		name:   "cpuprofile-one-package",
		vxArgs: []string{"-all", "./a", "--", "-cpuprofile=cpu.out"},
		goArgs: []string{"./a", "-cpuprofile=cpu.out"},
	},
	{
		name:   "cpuprofile-test-prefix",
		vxArgs: []string{"-all", "./a", "--", "-test.cpuprofile=cpu.out"},
		goArgs: []string{"./a", "-test.cpuprofile=cpu.out"},
	},
	{
		name:   "cpuprofile-selection-with-no-change",
		vxArgs: []string{"-since", "HEAD", "./a", "--", "-cpuprofile=cpu.out"},
		goArgs: []string{"./a", "-cpuprofile=cpu.out"},
	},
	{
		name:   "cpuprofile-multiple-packages",
		vxArgs: []string{"-since", "HEAD", "./...", "--", "-cpuprofile=cpu.out"},
		goArgs: []string{"./...", "-cpuprofile=cpu.out"},
	},
	{
		name:   "memprofile-blockprofile-mutexprofile-in-outputdir",
		files:  map[string]string{"prof/keep": ""},
		vxArgs: []string{"-all", "./b", "--", "-memprofile=mem.out", "-memprofilerate=1", "-blockprofile=block.out", "-blockprofilerate=1", "-mutexprofile=mutex.out", "-mutexprofilefraction=1", "-outputdir=prof"},
		goArgs: []string{"./b", "-memprofile=mem.out", "-memprofilerate=1", "-blockprofile=block.out", "-blockprofilerate=1", "-mutexprofile=mutex.out", "-mutexprofilefraction=1", "-outputdir=prof"},
	},
	{
		name:   "trace",
		vxArgs: []string{"-all", "./c", "--", "-trace", "trace.out"},
		goArgs: []string{"./c", "-trace", "trace.out"},
	},
	{
		name:   "cpuprofile-in-goflags",
		vxArgs: []string{"-since", "HEAD", "./..."},
		goArgs: []string{"./..."},
		env:    "-cpuprofile=cpu.out",
	},
	{
		name:   "cpuprofile-in-go-env-file",
		vxArgs: []string{"-since", "HEAD", "./a"},
		goArgs: []string{"./a"},
		goenv:  "GOFLAGS=-cpuprofile=cpu.out\n",
	},
	{
		name:    "bench-benchmem-benchtime",
		files:   map[string]string{"a/bench_test.go": benchFile},
		vxArgs:  []string{"-since", "HEAD", "./...", "--", "-run=^$", "-bench=.", "-benchmem", "-benchtime=1x"},
		goArgs:  []string{"./...", "-run=^$", "-bench=.", "-benchmem", "-benchtime=1x"},
		measure: true,
	},
	{
		name:    "bench-verbose",
		files:   map[string]string{"a/bench_test.go": benchFile},
		vxArgs:  []string{"-all", "./a", "--", "-v", "-bench=.", "-benchtime=1x"},
		goArgs:  []string{"./a", "-v", "-bench=.", "-benchtime=1x"},
		measure: true,
	},
	{
		name:    "bench-json",
		files:   map[string]string{"a/bench_test.go": benchFile},
		vxArgs:  []string{"-all", "./a", "--", "-json", "-run=^$", "-bench=.", "-benchtime=1x"},
		goArgs:  []string{"./a", "-json", "-run=^$", "-bench=.", "-benchtime=1x"},
		measure: true,
	},
	{
		name:    "bench-slow-json",
		files:   map[string]string{"a/bench_test.go": "package a\n\nimport (\n\t\"testing\"\n\t\"time\"\n)\n\nfunc BenchmarkA(b *testing.B) {\n\tfor i := 0; i < b.N; i++ {\n\t\ttime.Sleep(50 * time.Millisecond)\n\t}\n}\n"},
		vxArgs:  []string{"-all", "./a", "--", "-json", "-run=^$", "-bench=.", "-benchtime=2x"},
		goArgs:  []string{"./a", "-json", "-run=^$", "-bench=.", "-benchtime=2x"},
		measure: true,
		split:   true,
	},
	{
		name:    "bench-failing",
		files:   map[string]string{"a/bench_test.go": strings.Replace(benchFile, "_ = A()", "b.Fatal(\"slow\")", 1)},
		vxArgs:  []string{"-all", "./a", "--", "-run=^$", "-bench=.", "-benchtime=1x"},
		goArgs:  []string{"./a", "-run=^$", "-bench=.", "-benchtime=1x"},
		measure: true,
	},
	{
		name:    "bench-failing-json",
		files:   map[string]string{"a/bench_test.go": strings.Replace(benchFile, "_ = A()", "b.Fatal(\"slow\")", 1)},
		vxArgs:  []string{"-all", "./a", "--", "-json", "-run=^$", "-bench=.", "-benchtime=1x"},
		goArgs:  []string{"./a", "-json", "-run=^$", "-bench=.", "-benchtime=1x"},
		measure: true,
	},
	{
		name:   "fuzz-multiple-packages",
		files:  map[string]string{"f/f.go": "package f\n", "f/f_test.go": fuzzFile},
		vxArgs: []string{"-all", "./...", "--", "-fuzz=FuzzF", "-fuzztime=1x"},
		goArgs: []string{"./...", "-fuzz=FuzzF", "-fuzztime=1x"},
	},
	{
		name:   "fuzz-with-cpuprofile",
		files:  map[string]string{"f/f.go": "package f\n", "f/f_test.go": fuzzFile},
		vxArgs: []string{"-all", "./f", "--", "-fuzz=FuzzF", "-fuzztime=1x", "-cpuprofile=c.out"},
		goArgs: []string{"./f", "-fuzz=FuzzF", "-fuzztime=1x", "-cpuprofile=c.out"},
	},
	{
		name:   "fuzz-with-coverprofile",
		files:  map[string]string{"f/f.go": "package f\n", "f/f_test.go": fuzzFile},
		vxArgs: []string{"-all", "./f", "--", "-fuzz=FuzzF", "-fuzztime=1x", "-coverprofile=c.out"},
		goArgs: []string{"./f", "-fuzz=FuzzF", "-fuzztime=1x", "-coverprofile=c.out"},
	},
	{
		name:   "fuzz-no-match",
		files:  map[string]string{"f/f.go": "package f\n", "f/f_test.go": fuzzFile},
		vxArgs: []string{"-all", "./f", "--", "-fuzz=FuzzNone", "-fuzztime=1x"},
		goArgs: []string{"./f", "-fuzz=FuzzNone", "-fuzztime=1x"},
	},
}

func TestMeasureFlagsMatchGoTestWithoutRunningGoTest(t *testing.T) {
	for _, row := range measureRows {
		t.Run(row.name, func(t *testing.T) { measureParity(t, row, false) })
	}
}

func TestMeasureFlagsBuildNativelyWithoutGoTest(t *testing.T) {
	for _, row := range measureRows {
		if row.env != "" || row.goenv != "" {
			continue
		}
		t.Run(row.name, func(t *testing.T) { measureParity(t, row, true) })
	}
}

func measureParity(t *testing.T, row measureRow, native bool) {
	t.Helper()
	goDir, vxDir := committed(t, row.files), committed(t, row.files)
	t.Setenv("GOFLAGS", row.env)
	if row.goenv != "" {
		f := filepath.Join(t.TempDir(), "env")
		if err := os.WriteFile(f, []byte(row.goenv), 0o600); err != nil {
			t.Fatal(err)
		}
		t.Setenv("GOENV", f)
	}
	goCode, goOut, goErr := goTestFull(t, goDir, row.goArgs...)
	calls := goSpy(t)
	vxCode, vxOut, vxErr := run(t, vxDir, nativeArgs(native, row.vxArgs)...)
	spawnedGoTest(t, calls, native, vxOut != "")
	norm := normalizeJSON
	if row.measure {
		norm = normalizeMeasure
	}
	if row.split {
		norm = normalizeMeasureEvents
		for side, out := range map[string]string{"go test": goOut, "vxtest": vxOut} {
			if !splitBenchmark.MatchString(out) {
				t.Fatalf("%s wrote no benchmark name as its own event:\n%s", side, out)
			}
		}
	}
	if goCode != vxCode || !slices.Equal(norm(goOut), norm(vxOut)) {
		t.Fatalf("exit go test %d, vxtest %d\ngo test:\n%s\nvxtest:\n%s", goCode, vxCode, goOut, vxOut)
	}
	if g, v := untracked(t, goDir), untracked(t, vxDir); !slices.Equal(g, v) {
		t.Fatalf("files written: go test %v, vxtest %v", g, v)
	}
	if first, _, _ := strings.Cut(strings.TrimSpace(goErr), "\n"); first != "" && !strings.Contains(vxErr, first) {
		t.Fatalf("go test stderr %q missing from vxtest stderr %q", first, vxErr)
	}
	if strings.Contains(vxErr, "result cache does not support") {
		t.Fatalf("measure flag fell back: %q", vxErr)
	}
}

func TestFuzzingWritesTheFailingInputWhereGoTestDoes(t *testing.T) {
	if testing.Short() {
		t.Skip("builds a fuzz-instrumented binary on each side")
	}
	files := map[string]string{"f/f.go": "package f\n", "f/f_test.go": fuzzFile}
	goDir, vxDir := committed(t, files), committed(t, files)
	args := []string{"-fuzz=FuzzF", "-fuzztime=1000x", "-fuzzminimizetime=10x"}
	goCode, goOut, _ := goTestFull(t, goDir, append([]string{"./f"}, args...)...)
	calls := goSpy(t)
	vxCode, vxOut, _ := run(t, vxDir, append([]string{"-since", "HEAD", "./f", "--"}, args...)...)
	if runs := goTestRuns(t, calls); len(runs) > 0 {
		t.Fatalf("vxtest ran go test: %q", runs)
	}
	corpus := func(dir string) int {
		entries, _ := os.ReadDir(filepath.Join(dir, "f", "testdata", "fuzz", "FuzzF"))
		return len(entries)
	}
	const written = "Failing input written to testdata/fuzz/FuzzF/"
	if goCode != 1 || vxCode != goCode || corpus(goDir) != 1 || corpus(vxDir) != 1 || !strings.Contains(goOut, written) || !strings.Contains(vxOut, written) {
		t.Fatalf("exit go test %d, vxtest %d; corpus go %d, vxtest %d\ngo test:\n%s\nvxtest:\n%s", goCode, vxCode, corpus(goDir), corpus(vxDir), goOut, vxOut)
	}
}

func TestBenchtimeAloneIsServedFromTheResultCacheAsGoTestCachesIt(t *testing.T) {
	dir := repo(t)
	calls := goSpy(t)
	args := []string{"-all", "./a", "--", "-benchtime=1x"}
	if code, _, errOut := run(t, dir, args...); code != 0 || strings.Contains(errOut, "result cache does not support") {
		t.Fatalf("first run: code %d err %q", code, errOut)
	}
	code, out, errOut := run(t, dir, args...)
	if code != 0 || !strings.Contains(out, "(cached)") {
		t.Fatalf("second run: code %d out %q err %q", code, out, errOut)
	}
	if runs := goTestRuns(t, calls); len(runs) > 0 {
		t.Fatalf("vxtest ran go test: %q", runs)
	}
}
