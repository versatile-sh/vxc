package app_test

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

type coverRow struct {
	name     string
	files    map[string]string
	vxArgs   []string
	goArgs   []string
	env      string
	coverdir bool
	twice    bool
	measure  bool
	warmVx   []string
	warmGo   []string
	profile  string
}

var untested = map[string]string{
	"n/n.go": "package n\n\nfunc N() int {\n\tif N() > 0 {\n\t\treturn 2\n\t}\n\treturn 1\n}\n",
	"e/e.go": "package e\n\nconst E = 1\n",
}

var coverRows = []coverRow{
	{
		name:   "cover-with-untested-packages",
		files:  untested,
		vxArgs: []string{"-all", "./...", "--", "-cover"},
		goArgs: []string{"./...", "-cover"},
	},
	{
		name:   "cover-on-a-no-change-selection",
		files:  untested,
		vxArgs: []string{"-since", "HEAD", "./...", "--", "-cover"},
		goArgs: []string{"./...", "-cover"},
	},
	{
		name:   "cover-rerun-is-cached",
		vxArgs: []string{"-all", "./...", "--", "-cover"},
		goArgs: []string{"./...", "-cover"},
		twice:  true,
	},
	{
		name:   "cover-in-goflags",
		files:  untested,
		vxArgs: []string{"-all", "./..."},
		goArgs: []string{"./..."},
		env:    "-cover",
	},
	{
		name:     "cover-with-user-gocoverdir",
		vxArgs:   []string{"-all", "./...", "--", "-cover"},
		goArgs:   []string{"./...", "-cover"},
		coverdir: true,
	},
	{
		name:   "covermode-json",
		files:  untested,
		vxArgs: []string{"-all", "./...", "--", "-json", "-covermode=count"},
		goArgs: []string{"./...", "-json", "-covermode=count"},
	},
	{
		name:    "coverprofile-with-test-prefix-and-verbose",
		vxArgs:  []string{"-all", "./...", "--", "-test.coverprofile=c.out", "-v"},
		goArgs:  []string{"./...", "-test.coverprofile=c.out", "-v"},
		profile: "c.out",
	},
	{
		name:    "cover-race-defaults-to-atomic",
		files:   untested,
		vxArgs:  []string{"-all", "./...", "--", "-race", "-coverprofile=c.out"},
		goArgs:  []string{"./...", "-race", "-coverprofile=c.out"},
		profile: "c.out",
	},
	{
		name:   "coverpkg-every-package-json",
		files:  untested,
		vxArgs: []string{"-all", "./...", "--", "-json", "-covermode=count", "-coverpkg=./..."},
		goArgs: []string{"./...", "-json", "-covermode=count", "-coverpkg=./..."},
	},
	{
		name:    "coverprofile-coverpkg-every-package-on-a-no-change-selection",
		files:   untested,
		vxArgs:  []string{"-since", "HEAD", "./...", "--", "-covermode=atomic", "-coverpkg=./...", "-coverprofile=c.out"},
		goArgs:  []string{"./...", "-covermode=atomic", "-coverpkg=./...", "-coverprofile=c.out"},
		profile: "c.out",
	},
	{
		name:    "coverpkg-rerun-is-cached",
		files:   untested,
		vxArgs:  []string{"-all", "./...", "--", "-coverpkg=./a,./n", "-coverprofile=c.out"},
		goArgs:  []string{"./...", "-coverpkg=./a,./n", "-coverprofile=c.out"},
		twice:   true,
		profile: "c.out",
	},
	{
		name:   "coverpkg-pattern-nothing-depends-on",
		vxArgs: []string{"-all", "./a", "--", "-coverpkg=./a,./c"},
		goArgs: []string{"./a", "-coverpkg=./a,./c"},
	},
	{
		name:    "coverpkg-the-binary-links",
		vxArgs:  []string{"-all", "./b", "--", "-coverpkg=./a,./b", "-coverprofile=c.out"},
		goArgs:  []string{"./b", "-coverpkg=./a,./b", "-coverprofile=c.out"},
		profile: "c.out",
	},
	{
		name:    "coverprofile-with-untested-packages",
		files:   untested,
		vxArgs:  []string{"-all", "./...", "--", "-coverprofile=c.out"},
		goArgs:  []string{"./...", "-coverprofile=c.out"},
		profile: "c.out",
	},
	{
		name:    "coverprofile-rerun-is-cached",
		files:   untested,
		vxArgs:  []string{"-all", "./...", "--", "-coverprofile=c.out"},
		goArgs:  []string{"./...", "-coverprofile=c.out"},
		twice:   true,
		profile: "c.out",
	},
	{
		name:    "coverprofile-after-a-cover-run",
		vxArgs:  []string{"-all", "./...", "--", "-coverprofile=c.out"},
		goArgs:  []string{"./...", "-coverprofile=c.out"},
		warmVx:  []string{"-all", "./...", "--", "-cover"},
		warmGo:  []string{"./...", "-cover"},
		profile: "c.out",
	},
	{
		name:    "coverprofile-in-outputdir",
		files:   map[string]string{"out/keep": ""},
		vxArgs:  []string{"-all", "./...", "--", "-coverprofile=c.out", "-outputdir=out"},
		goArgs:  []string{"./...", "-coverprofile=c.out", "-outputdir=out"},
		profile: "out/c.out",
	},
	{
		name:    "coverprofile-in-goflags",
		vxArgs:  []string{"-all", "./..."},
		goArgs:  []string{"./..."},
		env:     "-coverprofile=c.out",
		profile: "c.out",
	},
	{
		name:    "coverprofile-with-a-failing-package",
		files:   map[string]string{"f/f.go": "package f\n\nfunc F() int { return 2 }\n", "f/f_test.go": failingTest},
		vxArgs:  []string{"-all", "./...", "--", "-coverprofile=c.out"},
		goArgs:  []string{"./...", "-coverprofile=c.out"},
		profile: "c.out",
	},
	{
		name:    "cover-with-bench",
		files:   map[string]string{"z/z.go": "package z\n\nfunc Z() int { return 1 }\n", "z/z_test.go": "package z\n\nimport \"testing\"\n\nfunc BenchmarkZ(b *testing.B) {\n\tfor b.Loop() {\n\t\tZ()\n\t}\n}\n"},
		vxArgs:  []string{"-all", "./z", "--", "-bench=.", "-benchtime=1x", "-coverprofile=c.out"},
		goArgs:  []string{"./z", "-bench=.", "-benchtime=1x", "-coverprofile=c.out"},
		measure: true,
		profile: "c.out",
	},
}

func profileLines(t *testing.T, path string) (string, []string) {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		return "missing", nil
	}
	head, body, _ := strings.Cut(string(b), "\n")
	lines := strings.Split(strings.TrimSpace(body), "\n")
	slices.Sort(lines)
	return head, lines
}

func TestCoverageFlagsMatchGoTestWithoutRunningGoTest(t *testing.T) {
	for _, row := range coverRows {
		t.Run(row.name, func(t *testing.T) { coverParity(t, row, false) })
	}
}

func TestCoverageFlagsBuildNativelyWithoutGoTest(t *testing.T) {
	for _, row := range coverRows {
		if row.env != "" {
			continue
		}
		t.Run(row.name, func(t *testing.T) { coverParity(t, row, true) })
	}
}

func nativeArgs(native bool, args []string) []string {
	if args == nil {
		return args
	}
	if !native {
		return slices.Concat([]string{"-build", "go"}, args)
	}
	return slices.Concat([]string{"-build", "native"}, args)
}

func spawnedGoTest(t *testing.T, calls string, native, wrote bool) {
	t.Helper()
	runs, compiles := goTestCalls(t, calls)
	switch {
	case len(runs) > 0:
		t.Fatalf("vxtest ran go test: %q", runs)
	case native && len(compiles) > 0:
		t.Fatalf("vxtest built with go test -c on the native path: %q", compiles)
	case !native && wrote && len(compiles) == 0:
		t.Fatalf("the go spy saw no test build, so it cannot see a go test run either")
	}
}

func coverParity(t *testing.T, row coverRow, native bool) {
	t.Helper()
	goDir, vxDir := committed(t, row.files), committed(t, row.files)
	t.Setenv("GOFLAGS", row.env)
	if row.coverdir {
		t.Setenv("GOCOVERDIR", t.TempDir())
	}
	if row.warmGo != nil {
		goTestFull(t, goDir, row.warmGo...)
	}
	goCode, goOut, goErr := goTestFull(t, goDir, row.goArgs...)
	if row.twice {
		goCode, goOut, goErr = goTestFull(t, goDir, row.goArgs...)
	}
	calls := goSpy(t)
	if row.warmVx != nil {
		run(t, vxDir, nativeArgs(native, row.warmVx)...)
	}
	vxCode, vxOut, vxErr := run(t, vxDir, nativeArgs(native, row.vxArgs)...)
	if row.twice {
		vxCode, vxOut, vxErr = run(t, vxDir, nativeArgs(native, row.vxArgs)...)
	}
	spawnedGoTest(t, calls, native, true)
	norm := normalizeJSON
	if row.measure {
		norm = normalizeMeasure
	}
	if goCode != vxCode || !slices.Equal(norm(goOut), norm(vxOut)) {
		t.Fatalf("exit go test %d, vxtest %d\ngo test:\n%s\nvxtest:\n%s", goCode, vxCode, goOut, vxOut)
	}
	if g, v := untracked(t, goDir), untracked(t, vxDir); !slices.Equal(g, v) {
		t.Fatalf("files written: go test %v, vxtest %v", g, v)
	}
	if row.profile != "" {
		gh, gl := profileLines(t, filepath.Join(goDir, row.profile))
		vh, vl := profileLines(t, filepath.Join(vxDir, row.profile))
		if gh != vh || !slices.Equal(gl, vl) {
			t.Fatalf("profile go test %q %q, vxtest %q %q", gh, gl, vh, vl)
		}
	}
	if first, _, _ := strings.Cut(strings.TrimSpace(goErr), "\n"); first != "" && !strings.Contains(vxErr, first) {
		t.Fatalf("go test stderr %q missing from vxtest stderr %q", first, vxErr)
	}
	if strings.Contains(vxErr, "result cache does not support") {
		t.Fatalf("coverage flag fell back: %q", vxErr)
	}
}
