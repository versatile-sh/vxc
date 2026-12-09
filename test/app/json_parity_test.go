package app_test

import (
	"encoding/json"
	"errors"
	"os/exec"
	"regexp"
	"slices"
	"strings"
	"testing"
)

var jsonNoise = []struct {
	re   *regexp.Regexp
	repl string
}{
	{regexp.MustCompile(`"Time":"[^"]*"`), `"Time":"T"`},
	{regexp.MustCompile(`"Elapsed":[0-9.e+-]+`), `"Elapsed":0`},
	{regexp.MustCompile(`[0-9]+\.[0-9]+s`), `Ns`},
	{regexp.MustCompile(`\([0-9]+(\.[0-9]+)?[a-z]+\)`), `(Ns)`},
	{regexp.MustCompile(`, [0-9]+ (second|minute)s?\]`), `, N]`},
	{regexp.MustCompile(`goroutine [0-9]+`), `goroutine N`},
	{regexp.MustCompile(`\+0x[0-9a-f]+`), ``},
	{regexp.MustCompile(`0x[0-9a-f]+`), `0xH`},
}

var pendingBenchmark = regexp.MustCompile(`^Benchmark[^a-z][^\t]*\t$`)

func mergeBenchmarkNames(out string) string {
	lines := strings.Split(out, "\n")
	var kept []string
	for i, line := range lines {
		var e struct{ Action, Package, Test, Output string }
		if json.Unmarshal([]byte(line), &e) != nil || e.Action != "output" || !pendingBenchmark.MatchString(e.Output) {
			kept = append(kept, line)
			continue
		}
		quoted, err := json.Marshal(e.Output)
		if err != nil {
			kept = append(kept, line)
			continue
		}
		merged := false
		for j := i + 1; j < len(lines) && !merged; j++ {
			var n struct{ Action, Package, Test string }
			if json.Unmarshal([]byte(lines[j]), &n) == nil && n.Action == "output" && n.Package == e.Package && n.Test == e.Test {
				lines[j] = strings.Replace(lines[j], `"Output":"`, `"Output":"`+string(quoted[1:len(quoted)-1]), 1)
				merged = true
			}
		}
		if !merged {
			kept = append(kept, line)
		}
	}
	return strings.Join(kept, "\n")
}

func normalizeJSON(out string) []string {
	return normalizeEvents(mergeBenchmarkNames(out))
}

func normalizeEvents(out string) []string {
	var got []string
	for line := range strings.SplitSeq(out, "\n") {
		if line == "" {
			continue
		}
		for _, n := range jsonNoise {
			line = n.re.ReplaceAllString(line, n.repl)
		}
		got = append(got, line)
	}
	slices.Sort(got)
	return got
}

func goTestJSON(t *testing.T, dir string, args ...string) (int, string) {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), "go", append([]string{"test"}, args...)...)
	cmd.Dir = dir
	out, err := cmd.Output()
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		return exit.ExitCode(), string(out)
	}
	if err != nil {
		t.Fatal(err)
	}
	return 0, string(out)
}

type jsonParityRow struct {
	name       string
	files      map[string]string
	pkgs       []string
	args       []string
	slow       bool
	goFallback bool
	nativeOnly bool
}

var jsonParityRows = []jsonParityRow{
	{
		name:  "build-error",
		files: map[string]string{"p/p_test.go": "package p\n\nimport \"testing\"\n\nfunc TestB(t *testing.T) { var x int = \"s\"; _ = x }\n"},
		pkgs:  []string{"./p"},
		args:  []string{"-json", "-count=1"},
	},
	{
		name:       "syntax-build-error",
		files:      map[string]string{"s/s.go": "package s\n\nfunc S() int { return 1 }\n", "s/s_test.go": "package s\n\nimport \"testing\"\n\nfunc TestS(t *testing.T) { if S() != 1 +* {} }\n"},
		pkgs:       []string{"./s"},
		args:       []string{"-json", "-count=1"},
		nativeOnly: true,
	},
	{
		name:  "source-build-error",
		files: map[string]string{"v/v.go": "package v\n\nfunc V() int { return missing }\n", "v/v_test.go": "package v\n\nimport \"testing\"\n\nfunc TestV(t *testing.T) {}\n"},
		pkgs:  []string{"./v"},
		args:  []string{"-json", "-count=1"},
	},
	{
		name:  "main-build-error",
		files: map[string]string{"mn/main.go": "package main\n\nfunc main() { _ = missing }\n", "mn/main_test.go": "package main_test\n\nimport \"testing\"\n\nfunc TestM(t *testing.T) {}\n"},
		pkgs:  []string{"./mn"},
		args:  []string{"-json", "-count=1"},
	},
	{
		name:  "xtest-build-error",
		files: map[string]string{"xt/xt.go": "package xt\n\nfunc X() int { return 1 }\n", "xt/xt_test.go": "package xt_test\n\nimport (\n\t\"testing\"\n\n\t\"example.com/m/xt\"\n)\n\nfunc TestX(t *testing.T) { var s string = xt.X(); _ = s }\n"},
		pkgs:  []string{"./xt"},
		args:  []string{"-json", "-count=1"},
	},
	{
		name: "dependency-build-error",
		files: map[string]string{
			"d/d.go":      "package d\n\nvar X int = \"bad\"\n",
			"p/p_test.go": "package p\n\nimport (\n\t\"testing\"\n\n\t\"example.com/m/d\"\n)\n\nfunc TestD(t *testing.T) { _ = d.X }\n",
		},
		pkgs:       []string{"./p"},
		args:       []string{"-json", "-count=1"},
		goFallback: true,
	},
	{
		name:  "vet-failure",
		files: map[string]string{"p/p_test.go": "package p\n\nimport (\n\t\"fmt\"\n\t\"testing\"\n)\n\nfunc TestV(t *testing.T) { fmt.Printf(\"%d\\n\", \"s\") }\n"},
		pkgs:  []string{"./p"},
		args:  []string{"-json", "-count=1"},
	},
	{
		name: "import-cycle",
		files: map[string]string{
			"cx/x.go":      "package cx\n\nimport _ \"example.com/m/cy\"\n",
			"cx/x_test.go": "package cx\n\nimport \"testing\"\n\nfunc TestX(t *testing.T) {}\n",
			"cy/y.go":      "package cy\n\nimport _ \"example.com/m/cx\"\n",
		},
		pkgs: []string{"./cx"},
		args: []string{"-json", "-count=1"},
	},
	{
		name:  "missing-import",
		files: map[string]string{"p/p_test.go": "package p\n\nimport (\n\t\"testing\"\n\n\t_ \"example.com/nope\"\n)\n\nfunc TestM(t *testing.T) {}\n"},
		pkgs:  []string{"./p"},
		args:  []string{"-json", "-count=1"},
	},
	{
		name:  "panic",
		files: map[string]string{"p/p_test.go": "package p\n\nimport \"testing\"\n\nfunc TestP(t *testing.T) { t.Log(\"before\"); panic(\"boom\") }\n"},
		pkgs:  []string{"./p"},
		args:  []string{"-json", "-count=1"},
	},
	{
		name:  "init-panic",
		files: map[string]string{"p/p_test.go": "package p\n\nimport \"testing\"\n\nfunc init() { panic(\"init boom\") }\n\nfunc TestI(t *testing.T) {}\n"},
		pkgs:  []string{"./p"},
		args:  []string{"-json", "-count=1"},
	},
	{
		name:  "os-exit",
		files: map[string]string{"p/p_test.go": "package p\n\nimport (\n\t\"os\"\n\t\"testing\"\n)\n\nfunc TestE(t *testing.T) { t.Log(\"x\"); os.Exit(1) }\n"},
		pkgs:  []string{"./p"},
		args:  []string{"-json", "-count=1"},
	},
	{
		name:  "timeout",
		files: map[string]string{"p/p_test.go": "package p\n\nimport (\n\t\"testing\"\n\t\"time\"\n)\n\nfunc TestT(t *testing.T) { time.Sleep(10 * time.Second) }\n"},
		pkgs:  []string{"./p"},
		args:  []string{"-json", "-count=1", "-timeout=2s"},
		slow:  true,
	},
	{
		name:  "timeout-verbose-parallel",
		files: map[string]string{"p/p_test.go": "package p\n\nimport (\n\t\"testing\"\n\t\"time\"\n)\n\nfunc TestA(t *testing.T) { t.Parallel(); t.Log(\"a\"); time.Sleep(10 * time.Second) }\n\nfunc TestB(t *testing.T) { t.Log(\"b\") }\n"},
		pkgs:  []string{"./p"},
		args:  []string{"-json", "-count=1", "-timeout=2s", "-v"},
		slow:  true,
	},
	{
		name: "verbose-parallel",
		files: map[string]string{"p/p_test.go": "package p\n\nimport \"testing\"\n\n" +
			"func TestA(t *testing.T) {\n\tt.Parallel()\n\tfor i := range 3 {\n\t\tt.Log(\"a\", i)\n\t}\n}\n\n" +
			"func TestB(t *testing.T) {\n\tt.Parallel()\n\tfor i := range 3 {\n\t\tt.Log(\"b\", i)\n\t}\n}\n\n" +
			"func TestC(t *testing.T) {\n\tt.Run(\"sub\", func(t *testing.T) { t.Log(\"sub\") })\n}\n"},
		pkgs: []string{"./p"},
		args: []string{"-json", "-count=1", "-v"},
	},
	{
		name:  "verbose-no-tests-run",
		files: map[string]string{"p/p_test.go": "package p\n\nimport \"testing\"\n\nfunc TestN(t *testing.T) {}\n"},
		pkgs:  []string{"./p"},
		args:  []string{"-json", "-count=1", "-v", "-run=^$"},
	},
}

func TestJSONStreamMatchesGoTest(t *testing.T) {
	for _, row := range jsonParityRows {
		t.Run(row.name, func(t *testing.T) {
			if row.slow && testing.Short() {
				t.Skip("sleeps for the -timeout")
			}
			dir := repo(t)
			write(t, dir, row.files)
			git(t, dir, "add", ".")
			git(t, dir, "commit", "-q", "-m", "case")

			goCode, goOut := goTestJSON(t, dir, slices.Concat(row.args, row.pkgs)...)
			vxCode, vxOut, _ := run(t, dir, slices.Concat([]string{"-all"}, row.pkgs, []string{"--"}, row.args)...)

			goNorm, vxNorm := normalizeJSON(goOut), normalizeJSON(vxOut)
			if goCode != vxCode || !slices.Equal(goNorm, vxNorm) {
				t.Fatalf("exit go test %d, vxtest %d\ngo test:\n%s\nvxtest:\n%s",
					goCode, vxCode, strings.Join(goNorm, "\n"), strings.Join(vxNorm, "\n"))
			}
		})
	}
}
