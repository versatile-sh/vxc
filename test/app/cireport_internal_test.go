package app

import (
	"encoding/json"
	"encoding/xml"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/versatile-sh/vxc/kit/load"
)

func stream(t *testing.T, evs ...event) []byte {
	t.Helper()
	var b []byte
	for _, e := range evs {
		e.Time = time.Unix(0, 0).UTC()
		line, err := json.Marshal(e)
		if err != nil {
			t.Fatal(err)
		}
		b = append(append(b, line...), '\n')
	}
	return b
}

func wellFormed(t *testing.T, raw []byte) junitSuites {
	t.Helper()
	dec := xml.NewDecoder(strings.NewReader(string(raw)))
	for {
		if _, err := dec.Token(); err != nil {
			if !errors.Is(err, io.EOF) {
				t.Fatalf("not well-formed XML: %v\n%s", err, raw)
			}
			break
		}
	}
	var got junitSuites
	if err := xml.Unmarshal(raw, &got); err != nil {
		t.Fatal(err)
	}
	return got
}

func TestJUnitIsValidForHostileNamesAndOutput(t *testing.T) {
	name := "TestWeird/a<b&c\"q'é"
	out := stream(t,
		event{Action: "run", Package: "example.com/p", Test: name},
		event{Action: "output", Package: "example.com/p", Test: name, Output: "    x_test.go:3: bad \x00 \x1b[31mred\x1b[0m \ufffe <tag> & ]]>\n"},
		event{Action: "fail", Package: "example.com/p", Test: name, Elapsed: 0.25},
		event{Action: "fail", Package: "example.com/p", Elapsed: 0.5},
	)
	pkg := parsePackage("example.com/p", "/r/p", outcome{output: out, failed: true})
	got := wellFormed(t, junitXML([]ciPackage{pkg}))
	if len(got.Suites) != 1 || len(got.Suites[0].Cases) != 1 || got.Suites[0].Cases[0].Name != name || got.Failures != 1 || got.Tests != 1 {
		t.Fatalf("suites %+v", got)
	}
}

func TestBuildFailureIsAnErrorCase(t *testing.T) {
	out := stream(t,
		event{Action: "build-output", Output: "# example.com/p [example.com/p.test]\n"},
		event{Action: "build-output", Output: "p/p_test.go:5:3: undefined: x\n"},
		event{Action: "output", Package: "example.com/p", Output: "FAIL\texample.com/p [build failed]\n"},
		event{Action: "fail", Package: "example.com/p"},
	)
	pkg := parsePackage("example.com/p", "/r/p", outcome{output: out, failed: true, buildFailed: true})
	got := wellFormed(t, junitXML([]ciPackage{pkg}))
	if got.Errors != 1 || got.Failures != 0 || got.Suites[0].Cases[0].Name != buildCase || got.Suites[0].Cases[0].Error == nil || !strings.Contains(got.Suites[0].Cases[0].Error.Body, "undefined: x") {
		t.Fatalf("suites %+v", got)
	}
}

func TestPackageWithoutTestsAndEmptyRunAreValidXML(t *testing.T) {
	pkg := parsePackage("example.com/n", "/r/n", outcome{summary: "?   \texample.com/n\t[no test files]"})
	if pkg.failed || len(pkg.cases) != 0 {
		t.Fatalf("package %+v", pkg)
	}
	c := &ciReport{junit: "x"}
	c.fold(pkg)
	for _, pkgs := range [][]ciPackage{c.pkgs, nil} {
		if got := wellFormed(t, junitXML(pkgs)); got.Tests != 0 || len(got.Suites) != 0 {
			t.Fatalf("suites %+v", got)
		}
	}
}

func TestPackageFailureWithoutAFailedTestKeepsItsOutput(t *testing.T) {
	out := stream(t,
		event{Action: "output", Package: "example.com/p", Output: "panic: init failed\n"},
		event{Action: "fail", Package: "example.com/p", Elapsed: 0.1},
	)
	pkg := parsePackage("example.com/p", "/r/p", outcome{output: out, failed: true})
	if len(pkg.cases) != 1 || pkg.cases[0].name != packageCase || pkg.cases[0].output != "panic: init failed" {
		t.Fatalf("cases %+v", pkg.cases)
	}
}

func TestSubtestFailuresAreLeavesInAnnotationsAndTheSummary(t *testing.T) {
	out := stream(t,
		event{Action: "output", Package: "example.com/p", Test: "TestA/sub", Output: "    a_test.go:9: boom\n"},
		event{Action: "fail", Package: "example.com/p", Test: "TestA/sub", Elapsed: 0.1},
		event{Action: "fail", Package: "example.com/p", Test: "TestA", Elapsed: 0.2},
		event{Action: "pass", Package: "example.com/p", Test: "TestB", Elapsed: 0.1},
		event{Action: "fail", Package: "example.com/p", Elapsed: 0.3},
	)
	pkg := parsePackage("example.com/p", "/r/p", outcome{output: out, failed: true})
	leaves := pkg.leafFailures()
	if len(leaves) != 1 || leaves[0].name != "TestA/sub" {
		t.Fatalf("leaves %+v", leaves)
	}
	c := &ciReport{junit: "x", root: "/r", workDir: "/r"}
	c.fold(pkg)
	lines := c.annotations()
	if len(lines) != 1 || lines[0] != "::error file=p/a_test.go,line=9,title=TestA/sub::    a_test.go:9: boom" {
		t.Fatalf("annotations %q", lines)
	}
	if c.stats.passed != 1 || c.stats.failed != 2 {
		t.Fatalf("stats %+v", c.stats)
	}
}

func TestAnnotationLocations(t *testing.T) {
	c := &ciReport{root: "/r", workDir: "/r"}
	pkg := ciPackage{path: "example.com/p", dir: "/r/pkg"}
	for _, row := range []struct {
		name string
		tc   ciCase
		want string
	}{
		{"log line", ciCase{name: "TestA", output: "    a_test.go:12: boom"}, "::error file=pkg/a_test.go,line=12,title=TestA::    a_test.go:12: boom"},
		{"stack frame in the repository", ciCase{name: "TestA", output: "panic: x\n\t/usr/local/go/src/testing/testing.go:10 +0x1\n\t/r/pkg/x.go:33 +0x1d"}, "::error file=pkg/x.go,line=33,title=TestA::panic: x%0A\t/usr/local/go/src/testing/testing.go:10 +0x1%0A\t/r/pkg/x.go:33 +0x1d"},
		{"build error", ciCase{name: buildCase, build: true, output: "./a.go:3:5: undefined: y"}, "::error file=a.go,line=3,title=example.com/p::./a.go:3:5: undefined: y"},
		{"no location", ciCase{name: "Test,A:1", output: "50% done\r\nnext"}, "::error title=Test%2CA%3A1::50%25 done%0D%0Anext"},
		{"no output", ciCase{name: "TestA"}, "::error title=TestA::failed"},
	} {
		if got := c.annotation(pkg, row.tc); got != row.want {
			t.Errorf("%s: got %q, want %q", row.name, got, row.want)
		}
	}
}

func TestAnnotationsAreCapped(t *testing.T) {
	c := &ciReport{junit: "x"}
	var cases []ciCase
	for i := range annotationsLimit + 3 {
		cases = append(cases, ciCase{name: "T" + string(rune('A'+i%26)) + strings.Repeat("x", i), status: "fail"})
	}
	c.fold(ciPackage{path: "p", failed: true, cases: cases})
	got := c.annotations()
	if len(got) != annotationsLimit+1 || !strings.Contains(got[annotationsLimit], "3 more failures") {
		t.Fatalf("got %d lines, last %q", len(got), got[len(got)-1])
	}
}

func TestPassingTestsAreNotKeptWithoutAJUnitFile(t *testing.T) {
	c := &ciReport{summary: "s"}
	var cases []ciCase
	for i := range 15 {
		cases = append(cases, ciCase{name: "T" + strings.Repeat("x", i), status: "pass", elapsed: float64(i)})
	}
	c.fold(ciPackage{path: "p", cases: cases})
	if len(c.pkgs) != 0 || c.stats.passed != 15 || len(c.slow) != summarySlowest || c.slow[0].elapsed != 14 || c.slow[summarySlowest-1].elapsed != 5 {
		t.Fatalf("pkgs %d stats %+v slow %+v", len(c.pkgs), c.stats, c.slow)
	}
	j := &ciReport{junit: "j"}
	j.fold(ciPackage{path: "p", cases: cases})
	if len(j.pkgs) != 1 || len(j.pkgs[0].cases) != 15 {
		t.Fatalf("a junit run keeps every case: %+v", j.pkgs)
	}
}

func TestMarkdownSummary(t *testing.T) {
	c := &ciReport{summary: "s", sel: ciSelection{known: true, selected: 2, total: 40, selectedSec: 3, totalSec: 30, base: "origin/main"}}
	c.fold(ciPackage{path: "example.com/p", elapsed: 1.5, cached: true, cases: []ciCase{{pkg: "example.com/p", name: "TestOK", status: "pass", elapsed: 1.5}}})
	c.fold(ciPackage{path: "example.com/q", failed: true, cases: []ciCase{{pkg: "example.com/q", name: "TestBad", status: "fail", output: "    q_test.go:4: has ``` fence\n" + strings.Repeat("line\n", 30)}}})
	got := c.markdown()
	for _, want := range []string{
		"## vxtest: FAIL",
		"- Selection: 2 of 40 packages, 10% of the recorded test time (3.0s of 30.0s), against `origin/main`",
		"- Packages: 2 with results, 1 failed, 1 from the cache",
		"- Tests: 1 passed, 1 failed, 0 skipped",
		"`TestBad` in `example.com/q`",
		"````\n    q_test.go:4: has ``` fence",
		"...\n````",
		"| `TestOK` | `example.com/p` | 1.50s |",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("summary lacks %q:\n%s", want, got)
		}
	}
	if strings.Count(got, "line\n") > summaryLines {
		t.Errorf("failure output is not cut to %d lines:\n%s", summaryLines, got)
	}
	if pass := (&ciReport{}).markdown(); !strings.HasPrefix(pass, "## vxtest: PASS") || !strings.Contains(pass, "every package") {
		t.Errorf("a run with no plan: %s", pass)
	}
}

func TestStepSummaryIsAppendedAndOtherFilesAreReplaced(t *testing.T) {
	dir := t.TempDir()
	step, other := filepath.Join(dir, "step.md"), filepath.Join(dir, "other.md")
	for _, f := range []string{step, other} {
		if err := os.WriteFile(f, []byte("before\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("GITHUB_STEP_SUMMARY", step)
	for _, f := range []string{step, other} {
		if err := writeSummary(f, []byte("report\n")); err != nil {
			t.Fatal(err)
		}
	}
	for f, want := range map[string]string{step: "before\nreport\n", other: "report\n"} {
		if got, _ := os.ReadFile(f); string(got) != want {
			t.Errorf("%s = %q, want %q", filepath.Base(f), got, want)
		}
	}
	if left, _ := filepath.Glob(filepath.Join(dir, ".vxtest-report-*")); len(left) != 0 {
		t.Errorf("temporary files left behind: %v", left)
	}
}

func TestReportingIsOffAndFreeWithoutTheFlags(t *testing.T) {
	t.Setenv("GITHUB_ACTIONS", "")
	dir := suite(t, map[string]string{})
	o, err := parse(dir, nil, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	if rep := newCIReport(o, dir); rep != nil || rep.wantsEvents() {
		t.Fatalf("no flags built a report: %+v", rep)
	}
	var off *ciReport
	off.add(nil, outcome{failed: true})
	off.setPlan(Plan{})
	off.finish(io.Discard)
	t.Setenv("GITHUB_ACTIONS", "true")
	if o, err = parse(dir, nil, io.Discard); err != nil {
		t.Fatal(err)
	}
	rep := newCIReport(o, dir)
	if rep == nil || rep.wantsEvents() {
		t.Fatalf("annotations alone must not ask for events: %+v", rep)
	}
	rep.add(&load.Package{ImportPath: "p"}, outcome{summary: "ok  \tp\t0.1s"})
	if !rep.ran || rep.stats.pkgs != 0 {
		t.Fatalf("a passing package was parsed for annotations alone: %+v", rep.stats)
	}
	rep.add(&load.Package{ImportPath: "p"}, outcome{summary: "FAIL\tp", failed: true})
	if rep.stats.pkgs != 1 || rep.stats.failedPkgs != 1 {
		t.Fatalf("a failing package was not parsed: %+v", rep.stats)
	}
	if o, err = parse(dir, []string{"-annotations", "none"}, io.Discard); err != nil || newCIReport(o, dir) != nil {
		t.Fatalf("-annotations none on GitHub Actions still reports: %v", err)
	}
}

func TestReportFlagsAreValidated(t *testing.T) {
	dir := suite(t, map[string]string{})
	for args, want := range map[string]string{
		"-annotations,xml": `unknown -annotations "xml"`,
		"-junit-always":    "-junit-always needs -junit",
	} {
		if _, err := parse(dir, strings.Split(args, ","), io.Discard); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: err = %v, want %q", args, err, want)
		}
	}
	if _, err := parse(dir, []string{"-junit", "j.xml", "-junit-always", "-summary", "s.md", "-annotations", "github"}, io.Discard); err != nil {
		t.Fatal(err)
	}
}
