package app_test

import (
	"bufio"
	"encoding/json"
	"encoding/xml"
	"errors"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

var reportTimes = regexp.MustCompile(`\(\d+\.\d+s\)|\t\d+\.\d+s\b`)

type junitFile struct {
	Tests  int `xml:"tests,attr"`
	Suites []struct {
		Name  string `xml:"name,attr"`
		Cases []struct {
			Classname string    `xml:"classname,attr"`
			Name      string    `xml:"name,attr"`
			Failure   *struct{} `xml:"failure"`
			Error     *struct{} `xml:"error"`
			Skipped   *struct{} `xml:"skipped"`
		} `xml:"testcase"`
	} `xml:"testsuite"`
}

func readJUnit(t *testing.T, file string) junitFile {
	t.Helper()
	raw, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	dec := xml.NewDecoder(strings.NewReader(string(raw)))
	for {
		if _, err := dec.Token(); err != nil {
			if !errors.Is(err, io.EOF) {
				t.Fatalf("%s is not well-formed XML: %v", file, err)
			}
			break
		}
	}
	var out junitFile
	if err := xml.Unmarshal(raw, &out); err != nil {
		t.Fatal(err)
	}
	return out
}

func reportEnv(t *testing.T) {
	t.Helper()
	t.Setenv("GITHUB_ACTIONS", "")
	t.Setenv("GITHUB_STEP_SUMMARY", "")
}

var reportFiles = map[string]string{
	"p/p.go": "package p\n",
	"p/p_test.go": `package p

import "testing"

func TestOK(t *testing.T) {}

func TestSkip(t *testing.T) { t.Skip("later") }

func TestGroup(t *testing.T) {
	t.Run("fine", func(t *testing.T) {})
	t.Run("x<y&z\"q'é", func(t *testing.T) { t.Error("broken <tag> & more") })
}
`,
	"q/q.go":      "package q\n",
	"q/q_test.go": "package q\n\nimport \"testing\"\n\nfunc TestQ(t *testing.T) { var x int = \"s\"; _ = x }\n",
	"r/r.go":      "package r\n",
}

func TestJUnitSetsEqualTheJSONStream(t *testing.T) {
	reportEnv(t)
	dir := repo(t)
	write(t, dir, reportFiles)
	git(t, dir, "add", ".")
	git(t, dir, "commit", "-q", "-m", "report")
	file := filepath.Join(t.TempDir(), "out", "junit.xml")
	code, out, errOut := run(t, dir, "-all", "-no-cache", "-junit", file, "--", "-json", "-count=1")
	if code != 1 {
		t.Fatalf("code %d\n%s", code, errOut)
	}
	want := map[string]map[string]bool{"pass": {}, "fail": {}, "skip": {}}
	failedPkgs := map[string]bool{}
	sc := bufio.NewScanner(strings.NewReader(out))
	sc.Buffer(nil, 1<<20)
	for sc.Scan() {
		var e struct{ Action, Package, Test string }
		if err := json.Unmarshal(sc.Bytes(), &e); err != nil {
			t.Fatalf("stdout is not go test -json: %q", sc.Text())
		}
		switch {
		case e.Test != "" && want[e.Action] != nil:
			want[e.Action][e.Package+"|"+e.Test] = true
		case e.Test == "" && e.Action == "fail":
			failedPkgs[e.Package] = true
		}
	}
	got := map[string]map[string]bool{"pass": {}, "fail": {}, "skip": {}}
	gotFailedPkgs := map[string]bool{}
	for _, s := range readJUnit(t, file).Suites {
		for _, c := range s.Cases {
			synthetic := strings.HasPrefix(c.Name, "[")
			switch {
			case c.Failure != nil && !synthetic:
				got["fail"][c.Classname+"|"+c.Name] = true
			case c.Skipped != nil:
				got["skip"][c.Classname+"|"+c.Name] = true
			case c.Failure == nil && c.Error == nil:
				got["pass"][c.Classname+"|"+c.Name] = true
			}
			if c.Failure != nil || c.Error != nil {
				gotFailedPkgs[s.Name] = true
			}
		}
	}
	for action := range want {
		if !slices.Equal(sortedKeys(want[action]), sortedKeys(got[action])) {
			t.Errorf("%s: -json %v, junit %v", action, sortedKeys(want[action]), sortedKeys(got[action]))
		}
	}
	if !slices.Equal(sortedKeys(failedPkgs), sortedKeys(gotFailedPkgs)) {
		t.Errorf("failed packages: -json %v, junit %v", sortedKeys(failedPkgs), sortedKeys(gotFailedPkgs))
	}
	if len(want["fail"]) == 0 || len(want["skip"]) == 0 || !failedPkgs["example.com/m/q"] {
		t.Fatalf("the scenario lost its failures, skips or build failure: %v %v %v", want["fail"], want["skip"], failedPkgs)
	}
}

func sortedKeys(m map[string]bool) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	slices.Sort(out)
	return out
}

func TestReportsKeepStdoutAndExitStatus(t *testing.T) {
	reportEnv(t)
	dir := repo(t)
	write(t, dir, map[string]string{"a/a.go": "package a\n\nfunc A() int { return 2 }\n"})
	base := []string{"-since", "HEAD", "-no-cache"}
	dir2 := t.TempDir()
	plainCode, plainOut, _ := run(t, dir, append(slices.Clone(base), "--", "-count=1")...)
	code, out, _ := run(t, dir, append(slices.Clone(base), "-junit", filepath.Join(dir2, "j.xml"), "-summary", filepath.Join(dir2, "s.md"), "-annotations", "github", "--", "-count=1")...)
	if code != 1 || plainCode != 1 || reportTimes.ReplaceAllString(out, "T") != reportTimes.ReplaceAllString(plainOut, "T") {
		t.Fatalf("exit %d vs %d\nwith reports:\n%s\nwithout:\n%s", code, plainCode, out, plainOut)
	}
	junit := readJUnit(t, filepath.Join(dir2, "j.xml"))
	failed := false
	for _, s := range junit.Suites {
		for _, c := range s.Cases {
			failed = failed || c.Failure != nil && c.Name == "TestB"
		}
	}
	if !failed || junit.Tests != 2 {
		t.Fatalf("junit %+v", junit)
	}
	md, err := os.ReadFile(filepath.Join(dir2, "s.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"## vxtest: FAIL", "Selection: 2 of 3 packages", "### Failed tests", "`TestB` in `example.com/m/b`", "b_test.go:7: B", "### Slowest tests"} {
		if !strings.Contains(string(md), want) {
			t.Errorf("summary lacks %q:\n%s", want, md)
		}
	}
}

func TestReportFilesAreWrittenOnlyWhenPackagesRan(t *testing.T) {
	reportEnv(t)
	dir := repo(t)
	write(t, dir, map[string]string{"docs/readme.md": "more\n"})
	out := t.TempDir()
	junit, summary := filepath.Join(out, "j.xml"), filepath.Join(out, "s.md")
	nothing := []string{"-since", "HEAD", "-ignore", "docs/**", "-junit", junit}
	if code, _, errOut := run(t, dir, nothing...); code != 0 {
		t.Fatalf("code %d %s", code, errOut)
	}
	if _, err := os.Stat(junit); !os.IsNotExist(err) {
		t.Fatalf("junit written with nothing selected: %v", err)
	}
	if code, _, errOut := run(t, dir, append(nothing, "-junit-always", "-summary", summary)...); code != 0 {
		t.Fatalf("code %d %s", code, errOut)
	}
	if got := readJUnit(t, junit); got.Tests != 0 || len(got.Suites) != 0 {
		t.Fatalf("junit %+v", got)
	}
	md, err := os.ReadFile(summary)
	if err != nil || !strings.Contains(string(md), "Selection: 0 of 3 packages") {
		t.Fatalf("summary %q err %v", md, err)
	}
}

func TestJUnitOfACachedRunListsTheSameTests(t *testing.T) {
	reportEnv(t)
	dir := repo(t)
	out := t.TempDir()
	names := func(file string) []string {
		var got []string
		for _, s := range readJUnit(t, file).Suites {
			for _, c := range s.Cases {
				got = append(got, c.Classname+"|"+c.Name)
			}
		}
		slices.Sort(got)
		return got
	}
	for i, f := range []string{"1.xml", "2.xml"} {
		if code, o, e := run(t, dir, "-all", "-junit", filepath.Join(out, f), "-summary", filepath.Join(out, "s"+f)); code != 0 {
			t.Fatalf("run %d: code %d\n%s\n%s", i, code, o, e)
		}
	}
	first, second := names(filepath.Join(out, "1.xml")), names(filepath.Join(out, "2.xml"))
	if len(first) != 3 || !slices.Equal(first, second) {
		t.Fatalf("fresh run %v, cached run %v", first, second)
	}
	md, _ := os.ReadFile(filepath.Join(out, "s2.xml"))
	if !regexp.MustCompile(`, [1-9][0-9]* from the cache`).Match(md) {
		t.Fatalf("the second run used no cache:\n%s", md)
	}
}

func TestAnnotationsPointAtTheFailingSource(t *testing.T) {
	reportEnv(t)
	dir := repo(t)
	write(t, dir, map[string]string{"a/a.go": "package a\n\nfunc A() int { return 2 }\n"})
	args := []string{"-since", "HEAD", "-no-cache", "-annotations"}
	_, out, errOut := run(t, dir, append(slices.Clone(args), "github", "--", "-count=1")...)
	if !strings.Contains(errOut, "::error file=b/b_test.go,line=7,title=TestB::") || strings.Contains(out, "::error") {
		t.Fatalf("stdout:\n%s\nstderr:\n%s", out, errOut)
	}
	if _, _, errOut := run(t, dir, append(slices.Clone(args), "none", "--", "-count=1")...); strings.Contains(errOut, "::error") {
		t.Fatalf("-annotations none printed annotations: %s", errOut)
	}
	if _, _, errOut := run(t, dir, "-since", "HEAD", "-no-cache", "--", "-count=1"); strings.Contains(errOut, "::error") {
		t.Fatalf("auto printed annotations outside GitHub Actions: %s", errOut)
	}
	t.Setenv("GITHUB_ACTIONS", "true")
	if _, _, errOut := run(t, dir, "-since", "HEAD", "-no-cache", "--", "-count=1"); !strings.Contains(errOut, "::error file=b/b_test.go,line=7,title=TestB::") {
		t.Fatalf("auto did not annotate on GitHub Actions: %s", errOut)
	}
}

func TestBuildFailureAnnotationNamesTheSourceFile(t *testing.T) {
	reportEnv(t)
	dir := repo(t)
	write(t, dir, reportFiles)
	git(t, dir, "add", ".")
	git(t, dir, "commit", "-q", "-m", "report")
	_, _, errOut := run(t, dir, "-all", "-no-cache", "-annotations", "github", "--", "-count=1")
	if !strings.Contains(errOut, "::error file=q/q_test.go,line=5,title=example.com/m/q::") {
		t.Fatalf("stderr:\n%s", errOut)
	}
}

func TestReportFlagUsageErrors(t *testing.T) {
	reportEnv(t)
	dir := repo(t)
	for _, args := range [][]string{{"-junit-always"}, {"-annotations", "xml"}} {
		if code, _, errOut := run(t, dir, args...); code != 2 || !strings.Contains(errOut, "vxtest:") {
			t.Errorf("%v: code %d %q", args, code, errOut)
		}
	}
}
