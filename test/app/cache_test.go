package app_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/versatile-sh/vxc/test/app"
	"github.com/versatile-sh/vxc/test/trace"
)

var reader = map[string]string{
	"go.mod":            "module example.com/r\n\ngo 1.22\n",
	"r/r.go":            "package r\n",
	"r/r_test.go":       "package r\n\nimport (\n\t\"os\"\n\t\"testing\"\n)\n\nfunc TestRead(t *testing.T) {\n\tb, err := os.ReadFile(\"testdata/in.txt\")\n\tif err != nil || string(b) == \"bad\\n\" || os.Getenv(\"VXTEST_FIXTURE_MODE\") == \"fail\" {\n\t\tt.Fatal(\"bad input\")\n\t}\n}\n",
	"r/testdata/in.txt": "good\n",
	"q/q.go":            "package q\n",
	"q/q_test.go":       "package q\n\nimport \"testing\"\n\nfunc TestQ(t *testing.T) {}\n",
	"none/none.go":      "package none\n",
}

func TestResultCacheHitsOnUnchangedInputsAcrossNewMtimes(t *testing.T) {
	env(t)
	dir := t.TempDir()
	write(t, dir, reader)
	git(t, dir, "init", "-q", "-b", "main")
	cache := t.TempDir()
	args := []string{"-all", "-cache", cache}
	code, out, errOut := run(t, dir, args...)
	if code != 0 || strings.Contains(out, "(cached)") || !strings.Contains(out, "?   \texample.com/r/none\t[no test files]") {
		t.Fatalf("first run: code %d out %q err %q", code, out, errOut)
	}
	later := time.Now().Add(time.Hour)
	filepath.WalkDir(dir, func(p string, _ os.DirEntry, _ error) error { return os.Chtimes(p, later, later) })
	code, out, _ = run(t, dir, args...)
	if code != 0 || strings.Count(out, "(cached)") != 2 {
		t.Fatalf("unchanged inputs with new mtimes must hit: code %d out %q", code, out)
	}
	write(t, dir, map[string]string{"q/default.etcd": "a file a test run left behind\n"})
	code, out, _ = run(t, dir, args...)
	if code != 0 || strings.Count(out, "(cached)") != 2 {
		t.Fatalf("a file that is not a build input must not invalidate: code %d out %q", code, out)
	}
	write(t, dir, map[string]string{"q/q_test.go": "package q\n\nimport \"testing\"\n\nfunc TestQ(t *testing.T) {}\n\nfunc TestQ2(t *testing.T) {}\n"})
	code, out, _ = run(t, dir, args...)
	if code != 0 || strings.Count(out, "(cached)") != 1 || !strings.Contains(out, "ok  \texample.com/r/q\t0.") {
		t.Fatalf("a changed source file must rerun its package: code %d out %q", code, out)
	}
	write(t, dir, map[string]string{"r/testdata/in.txt": "other\n"})
	code, out, _ = run(t, dir, args...)
	if code != 0 || strings.Count(out, "(cached)") != 1 || !strings.Contains(out, "ok  \texample.com/r/r\t0.") {
		t.Fatalf("a changed file the test read must rerun it: code %d out %q", code, out)
	}
	t.Setenv("VXTEST_FIXTURE_MODE", "fail")
	code, out, _ = run(t, dir, args...)
	if code != 1 || !strings.Contains(out, "FAIL\texample.com/r/r") {
		t.Fatalf("a changed environment variable the test read must rerun it: code %d out %q", code, out)
	}
	code, out, _ = run(t, dir, args...)
	if code != 1 || strings.Contains(out, "FAIL\texample.com/r/r\t(cached)") {
		t.Fatalf("a failure is never cached: code %d out %q", code, out)
	}
}

var neutral = map[string]string{
	"go.mod":            "module example.com/n\n\ngo 1.22\n",
	"n/n.go":            "package n\n\nconst Base = 7\n\nfunc F() int {\n\treturn Base\n}\n",
	"n/n_test.go":       "package n\n\nimport (\n\t\"os\"\n\t\"testing\"\n)\n\nfunc TestF(t *testing.T) {\n\tb, err := os.ReadFile(\"testdata/in.txt\")\n\tif err != nil || F() < 7 || string(b) == \"bad\\n\" || os.Getenv(\"VXTEST_FIXTURE_MODE\") == \"fail\" {\n\t\tt.Fatal(\"bad input\")\n\t}\n}\n",
	"n/testdata/in.txt": "good\n",
}

var linkPhase = regexp.MustCompile(`(: |, )link [0-9.]+s cpu`)

func TestACodeNeutralEditReplaysTheResultOfTheSameLinkedTestBinary(t *testing.T) {
	env(t)
	dir := t.TempDir()
	write(t, dir, neutral)
	git(t, dir, "init", "-q", "-b", "main")
	args := []string{"-all", "-cache", t.TempDir()}
	step := func(name string, files map[string]string, wantCode int, want string) {
		t.Helper()
		write(t, dir, files)
		if code, out, errOut := run(t, dir, args...); code != wantCode || !strings.Contains(out, want) {
			t.Fatalf("%s: code %d out %q err %q, want code %d and %q", name, code, out, errOut, wantCode, want)
		}
	}
	step("first run", nil, 0, "ok  \texample.com/n/n\t0.")
	step("a code-neutral edit", map[string]string{"n/n.go": "package n\n\nconst Base = 7\n\nfunc F() int {\n\treturn 0*3 + Base\n}\n"}, 0, "ok  \texample.com/n/n\t(cached)")
	if code, out, errOut := run(t, dir, args...); code != 0 || !strings.Contains(out, "ok  \texample.com/n/n\t(cached)") || linkPhase.MatchString(errOut) {
		t.Fatalf("the run after a code-neutral edit must hit the source key with no link: code %d out %q err %q", code, out, errOut)
	}
	step("a changed file the test read", map[string]string{"n/testdata/in.txt": "other\n"}, 0, "ok  \texample.com/n/n\t0.")
	t.Setenv("VXTEST_FIXTURE_MODE", "fail")
	step("a changed environment variable the test read", nil, 1, "FAIL\texample.com/n/n")
	t.Setenv("VXTEST_FIXTURE_MODE", "")
	if err := os.Unsetenv("VXTEST_FIXTURE_MODE"); err != nil {
		t.Fatal(err)
	}
	step("the environment as it was", nil, 0, "ok  \texample.com/n/n\t(cached)")
	step("a code-changing edit", map[string]string{"n/n.go": "package n\n\nconst Base = 7\n\nfunc F() int {\n\treturn Base - 1\n}\n"}, 1, "FAIL\texample.com/n/n")
}

func TestResultCacheJSONAndUnsupportedFlags(t *testing.T) {
	env(t)
	dir := t.TempDir()
	write(t, dir, reader)
	cache := t.TempDir()
	run(t, dir, "-all", "-cache", cache)
	code, out, _ := run(t, dir, "-all", "-cache", cache, "--", "-json")
	if code != 0 || !strings.Contains(out, `"Action":"pass","Package":"example.com/r/q"`) && !strings.Contains(out, `"Package":"example.com/r/q","Action":"pass"`) {
		t.Fatalf("json: code %d out %q", code, out)
	}
	code, out, errOut := run(t, dir, "-all", "-cache", cache, "--", "-fullpath")
	if code != 0 || !strings.Contains(errOut, "does not support") || !strings.Contains(out, "ok  \texample.com/r/q") {
		t.Fatalf("unsupported flag must fall back to go test: code %d out %q err %q", code, out, errOut)
	}
}

func TestRecordedCostWeighsTheSelection(t *testing.T) {
	dir := repo(t)
	cache := t.TempDir()
	run(t, dir, "-all", "-cache", cache, "--", "-count=1")
	write(t, dir, map[string]string{"c/c.go": "package c\n\nconst Y = 1\n"})
	code, out, errOut := run(t, dir, "-dry-run", "-format", "json", "-cache", cache, "-since", "HEAD")
	var plan app.Plan
	if err := json.Unmarshal([]byte(out), &plan); err != nil || code != 0 {
		t.Fatalf("code %d: %v\n%s", code, err, out)
	}
	if plan.Cost == nil || plan.Cost.Recorded != 3 || plan.Cost.SelectedSeconds <= 0 || plan.Cost.SelectedSeconds >= plan.Cost.TotalSeconds || !strings.Contains(errOut, "of recorded test time selected") {
		t.Fatalf("cost %+v err %q", plan.Cost, errOut)
	}
}

func TestStatsListsTestsAndFlips(t *testing.T) {
	env(t)
	dir := t.TempDir()
	write(t, dir, reader)
	git(t, dir, "init", "-q", "-b", "main")
	cache := t.TempDir()
	run(t, dir, "-all", "-cache", cache, "--", "-count=1")
	t.Setenv("VXTEST_FIXTURE_MODE", "fail")
	run(t, dir, "-all", "-cache", cache, "--", "-count=1")
	var out strings.Builder
	if code := app.StatsCmd(t.Context(), dir, []string{"-cache", cache, "-format", "json"}, &out, &out); code != 0 {
		t.Fatalf("code %d: %s", code, out.String())
	}
	var s app.Stats
	if err := json.Unmarshal([]byte(out.String()), &s); err != nil {
		t.Fatal(err)
	}
	if len(s.Packages) != 2 || len(s.Tests) != 2 || len(s.Flaky) != 1 || s.Flaky[0].Name != "example.com/r/r TestRead" {
		t.Fatalf("stats %+v", s)
	}
}

func TestUnreadableDirectoryFailsTheRun(t *testing.T) {
	env(t)
	dir := t.TempDir()
	write(t, dir, map[string]string{"go.mod": "module example.com/u\n\ngo 1.22\n", "a_test.go": "package u\n\nimport \"testing\"\n\nfunc TestOK(t *testing.T) {}\n", "locked/x_test.go": "package u\n"})
	if err := os.Chmod(filepath.Join(dir, "locked"), 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(filepath.Join(dir, "locked"), 0o750) })
	code, out, errOut := run(t, dir, "-all", "--", "-count=1")
	if code != 1 || !strings.Contains(out, "[setup failed]") || !strings.Contains(out, "permission denied") {
		t.Fatalf("an unreadable directory must fail the run as go test does: code %d out %q err %q", code, out, errOut)
	}
}

func TestRerunReusesTheLinkedBinaryOfAnUncachedPackage(t *testing.T) {
	env(t)
	dir := t.TempDir()
	write(t, dir, map[string]string{
		"go.mod":      "module example.com/k\n\ngo 1.22\n",
		"f/f_test.go": "package f\n\nimport \"testing\"\n\nfunc TestF(t *testing.T) { t.Fatal(\"red\") }\n",
		"e/e_test.go": "package e\n\nimport (\n\t\"os\"\n\t\"testing\"\n)\n\nfunc TestMain(m *testing.M) { os.Exit(0) }\n",
	})
	cache := t.TempDir()
	links := func() (map[string]trace.Phase, string) {
		tf := filepath.Join(t.TempDir(), "trace.json")
		code, out, errOut := run(t, dir, "-all", "-cache", cache, "-trace", tf, "--", "-count=1")
		if code != 1 || !strings.Contains(out, "FAIL\texample.com/k/f") || !strings.Contains(out, "ok  \texample.com/k/e") {
			t.Fatalf("code %d out %q err %q", code, out, errOut)
		}
		b, err := os.ReadFile(tf)
		if err != nil {
			t.Fatal(err)
		}
		var tr trace.Trace
		if err := json.Unmarshal(b, &tr); err != nil {
			t.Fatal(err)
		}
		got := map[string]trace.Phase{}
		for _, p := range []string{"example.com/k/f", "example.com/k/e"} {
			if pk := tr.Packages[p]; pk != nil && pk.Phases[trace.Link] != nil {
				got[p] = *pk.Phases[trace.Link]
			}
		}
		return got, out
	}
	links()
	got, _ := links()
	for p, ph := range got {
		if ph.Actions != 1 || ph.Cached != 1 {
			t.Fatalf("an unchanged failing or uncacheable package must reuse its linked binary: %s %+v", p, ph)
		}
	}
	if len(got) != 2 {
		t.Fatalf("both packages must report a reused link: %+v", got)
	}
	write(t, dir, map[string]string{"f/f_test.go": "package f\n\nimport \"testing\"\n\nfunc TestF(t *testing.T) { t.Fatal(\"still red\") }\n"})
	_, out := links()
	if !strings.Contains(out, "still red") {
		t.Fatalf("a changed package must link a new binary, not reuse the old one: %q", out)
	}
}

func TestCountOneNeitherReadsNorWritesResults(t *testing.T) {
	env(t)
	dir := t.TempDir()
	write(t, dir, reader)
	git(t, dir, "init", "-q", "-b", "main")
	cache := t.TempDir()
	run(t, dir, "-all", "-cache", cache, "--", "-count=1")
	code, out, errOut := run(t, dir, "-all", "-cache", cache)
	if code != 0 || strings.Contains(out, "(cached)") {
		t.Fatalf("a -count=1 run must not store results, as go test does: code %d out %q err %q", code, out, errOut)
	}
	code, out, errOut = run(t, dir, "-all", "-cache", cache, "--", "-count=1")
	if code != 0 || strings.Contains(out, "(cached)") || !strings.Contains(out, "ok  \texample.com/r/q\t0.") {
		t.Fatalf("-count=1 must run every test again, as go test does: code %d out %q err %q", code, out, errOut)
	}
}

func linkPhases(t *testing.T, dir string, args ...string) (map[string]trace.Phase, string) {
	t.Helper()
	tf := filepath.Join(t.TempDir(), "trace.json")
	code, out, errOut := run(t, dir, append([]string{"-trace", tf}, args...)...)
	if code != 0 {
		t.Fatalf("code %d out %q err %q", code, out, errOut)
	}
	b, err := os.ReadFile(tf)
	if err != nil {
		t.Fatal(err)
	}
	var tr trace.Trace
	if err := json.Unmarshal(b, &tr); err != nil {
		t.Fatal(err)
	}
	got := map[string]trace.Phase{}
	for p, pk := range tr.Packages {
		if pk.Phases[trace.Link] != nil {
			got[p] = *pk.Phases[trace.Link]
		}
	}
	return got, out
}

func TestUnchangedLinkInputsReuseTheBinaryAcrossFlagsAndInputs(t *testing.T) {
	env(t)
	dir := t.TempDir()
	write(t, dir, reader)
	git(t, dir, "init", "-q", "-b", "main")
	cache := t.TempDir()
	linkPhases(t, dir, "-all", "-cache", cache)
	for _, step := range []struct {
		why     string
		change  map[string]string
		flags   []string
		goflags string
	}{
		{"other test flags", nil, []string{"--", "-short", "-run", "Test"}, ""},
		{"a changed file the test read", map[string]string{"r/testdata/in.txt": "other\n"}, nil, ""},
		{"test flags in GOFLAGS", nil, nil, "-short -timeout=9m"},
	} {
		t.Setenv("GOFLAGS", step.goflags)
		write(t, dir, step.change)
		got, out := linkPhases(t, dir, append([]string{"-all", "-cache", cache}, step.flags...)...)
		if strings.Contains(out, "example.com/r/r\t(cached)") || got["example.com/r/r"].Cached != 1 || got["example.com/r/r"].Actions != 1 {
			t.Fatalf("%s must rerun the test with the binary already linked: %+v out %q", step.why, got, out)
		}
	}
}
