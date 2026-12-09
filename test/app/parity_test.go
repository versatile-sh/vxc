package app_test

import (
	"os/exec"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/versatile-sh/vxc/test/app"
)

const failingTest = "package f\n\nimport \"testing\"\n\nfunc TestF(t *testing.T) { t.Fatal(\"f\") }\n"

func withFailing(t *testing.T) string {
	t.Helper()
	dir := repo(t)
	write(t, dir, map[string]string{"f/f.go": "package f\n", "f/f_test.go": failingTest})
	git(t, dir, "add", ".")
	git(t, dir, "commit", "-q", "-m", "failing package")
	return dir
}

func touch(t *testing.T, dir string) {
	t.Helper()
	write(t, dir, map[string]string{"c/c.go": "package c\n\nconst X = 1\n"})
}

func TestAKnownFailingPackageOutsideTheSelectionFailsTheRunAndIsNamed(t *testing.T) {
	dir := withFailing(t)
	if code, _, _ := run(t, dir, "-all", "./..."); code != 1 {
		t.Fatalf("setup: code %d", code)
	}
	touch(t, dir)
	code, out, errOut := run(t, dir, "-since", "HEAD")
	if code != 1 || !strings.Contains(errOut, "vxtest: FAIL example.com/m/f:") || strings.Contains(out, "example.com/m/f") {
		t.Fatalf("code %d out %q err %q", code, out, errOut)
	}
	code, _, errOut = run(t, dir, "-since", "HEAD", "--", "-c")
	if code != 0 || strings.Contains(errOut, "vxtest: FAIL") {
		t.Fatalf("-c: code %d err %q", code, errOut)
	}
}

func TestAFixedPackageOutsideTheSelectionIsNoLongerKnownToFail(t *testing.T) {
	dir := withFailing(t)
	run(t, dir, "-all", "./...")
	write(t, dir, map[string]string{"f/f_test.go": strings.Replace(failingTest, "t.Fatal(\"f\")", "_ = t", 1)})
	git(t, dir, "commit", "-qam", "fix")
	touch(t, dir)
	if code, out, errOut := run(t, dir, "-since", "HEAD"); code != 0 {
		t.Fatalf("code %d out %q err %q", code, out, errOut)
	}
}

func TestAnUnparsableTimeoutExitsTwoInEveryMode(t *testing.T) {
	dir := repo(t)
	for _, args := range [][]string{{"./a", "--", "-timeout=abc"}, {"-all", "./a", "--", "-timeout=abc"}, {"-all", "-no-cache", "./a", "--", "-timeout=abc"}} {
		code, _, errOut := run(t, dir, args...)
		if code != 2 || !strings.Contains(errOut, `invalid value "abc" for flag -timeout: parse error`) {
			t.Fatalf("%v: code %d err %q", args, code, errOut)
		}
	}
}

func TestATestFlagInGOFLAGSReachesTheResultCachePath(t *testing.T) {
	dir := repo(t)
	write(t, dir, map[string]string{"s/s.go": "package s\n", "s/s_test.go": "package s\n\nimport (\n\t\"testing\"\n\t\"time\"\n)\n\nfunc TestS(t *testing.T) { time.Sleep(5 * time.Second) }\n"})
	t.Setenv("GOFLAGS", "-timeout=1s")
	code, out, errOut := run(t, dir, "-all", "./s")
	if code != 1 || !strings.Contains(out, "panic: test timed out after 1s") {
		t.Fatalf("code %d out %q err %q", code, out, errOut)
	}
}

func TestATestBinaryThatClearsItsOwnTimeoutIsQuitAfterTheGrace(t *testing.T) {
	dir := repo(t)
	write(t, dir, map[string]string{"w/w.go": "package w\n", "w/w_test.go": "package w\n\nimport (\n\t\"flag\"\n\t\"os\"\n\t\"testing\"\n\t\"time\"\n)\n\nfunc TestMain(m *testing.M) {\n\tflag.Parse()\n\t_ = flag.Set(\"test.timeout\", \"0s\")\n\tos.Exit(m.Run())\n}\n\nfunc TestW(t *testing.T) {\n\tgo func() {\n\t\tfor {\n\t\t\ttime.Sleep(time.Hour)\n\t\t}\n\t}()\n\tselect {}\n}\n"})
	t.Cleanup(app.ShortenKill(0, 5*time.Second))
	code, out, errOut := run(t, dir, "-all", "./w", "--", "-timeout=1s")
	if code != 1 || !strings.Contains(out, "SIGQUIT: quit") || !strings.Contains(out, "*** Test killed with quit: ran too long (1s).\n") || !strings.Contains(out, "FAIL\texample.com/m/w\t") {
		t.Fatalf("code %d out %q err %q", code, out, errOut)
	}
}

func TestATextRunEndsWithFAILAndNamesNoTestsToRunLikeGoTest(t *testing.T) {
	dir := withFailing(t)
	_, out, _ := run(t, dir, "-all", "./...")
	if !strings.HasSuffix(out, "\nFAIL\n") {
		t.Fatalf("a failed run ends with a FAIL line: %q", out)
	}
	for range 2 {
		_, out, _ = run(t, dir, "-all", "./a", "--", "-run=^$")
		if !strings.Contains(out, "example.com/m/a\t") || !strings.HasSuffix(strings.TrimSpace(out), " [no tests to run]") {
			t.Fatalf("%q", out)
		}
	}
	if !strings.Contains(out, "(cached) [no tests to run]") {
		t.Fatalf("the second run is a hit: %q", out)
	}
}

func TestAJSONRunHasTheOkOutputEventAndNoFinalFAIL(t *testing.T) {
	dir := withFailing(t)
	for _, cached := range []string{"", "(cached)"} {
		_, out, _ := run(t, dir, "-all", "./a", "./f", "--", "-json")
		ok := `"Output":"ok  \texample.com/m/a\t`
		if !strings.Contains(out, ok) || cached != "" && !strings.Contains(out, ok+"(cached)\\n") || strings.Contains(out, "\"Output\":\"FAIL\\n\"}") {
			t.Fatalf("cached %q: %q", cached, out)
		}
	}
}

func TestAJSONRunPrintsNothingOnStderrWhenItPasses(t *testing.T) {
	dir := repo(t)
	code, _, errOut := run(t, dir, "-all", "./...", "--", "-json")
	if code != 0 || errOut != "" {
		t.Fatalf("a tool that reads stderr as errors (gotestsum) needs it empty: code %d err %q", code, errOut)
	}
	if _, _, errOut = run(t, dir, "-all", "./..."); !strings.Contains(errOut, "wall") {
		t.Fatalf("the text run keeps its summary: %q", errOut)
	}
}

func TestAnUnknownFlagAndItsArgumentReachTheTestBinaryAfterThePackages(t *testing.T) {
	dir := repo(t)
	write(t, dir, map[string]string{"p/p.go": "package p\n", "p/p_test.go": "package p\n\nimport (\n\t\"flag\"\n\t\"testing\"\n)\n\nvar mine = flag.String(\"mine\", \"\", \"\")\n\nfunc TestP(t *testing.T) { t.Logf(\"mine=%s args=%v\", *mine, flag.Args()) }\n"})
	_, out, errOut := run(t, dir, "-all", "./p", "--", "-v", "-mine=3", "extra")
	if !strings.Contains(out, "mine=3 args=[extra]") {
		t.Fatalf("out %q err %q", out, errOut)
	}
}

const reportOrderTests = `package r

import (
	"fmt"
	"testing"
	"time"
)

func TestFail(t *testing.T) { t.Error("boom") }

func TestBeforeAfter(t *testing.T) {
	t.Log("before")
	fmt.Println("stdout line")
	t.Error("fail")
	t.Log("after\nmulti")
}

func TestPassLog(t *testing.T) {
	fmt.Println("printed by a passing test")
	t.Log("hidden")
}

func TestSkip(t *testing.T) { t.Skip("skipped") }

func TestIndentedStdout(t *testing.T) {
	fmt.Println("    indented before")
	t.Error("err")
	fmt.Println("    indented after")
}

func TestSub(t *testing.T) {
	t.Log("parent before")
	t.Run("ok", func(t *testing.T) { t.Log("sub ok log") })
	t.Run("bad", func(t *testing.T) {
		t.Log("sub bad log")
		t.Run("deep", func(t *testing.T) { t.Error("deep fail") })
		t.Error("sub bad")
	})
	t.Run("skip", func(t *testing.T) { t.Skip("sk") })
	t.Log("parent after")
}

func TestOnlyParentFails(t *testing.T) {
	t.Run("ok", func(t *testing.T) { t.Log("x") })
	t.Fatal("parent")
}

func TestParallelSlow(t *testing.T) {
	t.Parallel()
	t.Log("slow")
	time.Sleep(200 * time.Millisecond)
	t.Error("slow fail")
}

func TestParallelFast(t *testing.T) {
	t.Parallel()
	t.Log("fast")
	t.Error("fast fail")
}
`

var goTestTimes = regexp.MustCompile(`\(\d+\.\d+s\)|\t\d+\.\d+s[\n\t]`)

func TestGoTestTimesMasksEveryTimeGoTestPrints(t *testing.T) {
	for _, tc := range []struct{ a, b string }{
		{"ok  \texample.com/m/a\t1.011s\n", "ok  \texample.com/m/a\t1.013s\n"},
		{"ok  \texample.com/m/a\t1.011s\tcoverage: 0.0% of statements\n", "ok  \texample.com/m/a\t1.013s\tcoverage: 0.0% of statements\n"},
		{"--- PASS: TestA (0.01s)\n", "--- PASS: TestA (0.02s)\n"},
	} {
		if a, b := goTestTimes.ReplaceAllString(tc.a, "T"), goTestTimes.ReplaceAllString(tc.b, "T"); a != b {
			t.Errorf("%q and %q mask to %q and %q", tc.a, tc.b, a, b)
		}
	}
	if a, b := goTestTimes.ReplaceAllString("ok  \ta\t1.0s\tcoverage: 1.0% of statements\n", "T"), goTestTimes.ReplaceAllString("ok  \ta\t1.0s\tcoverage: 2.0% of statements\n", "T"); a == b {
		t.Errorf("coverage figures masked: %q", a)
	}
}

func TestFailingTextOutputMatchesGoTestByteForByte(t *testing.T) {
	dir := repo(t)
	write(t, dir, map[string]string{"r/r.go": "package r\n", "r/r_test.go": reportOrderTests})
	for _, flags := range [][]string{nil, {"-run=^Test(Fail|BeforeAfter|PassLog|Skip|IndentedStdout|Sub|OnlyParentFails)$", "-v"}} {
		cmd := exec.CommandContext(t.Context(), "go", append([]string{"test", "-count=1"}, append(flags, "./r")...)...)
		cmd.Dir = dir
		want, _ := cmd.Output()
		_, got, errOut := run(t, dir, append([]string{"-all", "./r", "--"}, flags...)...)
		if w, g := goTestTimes.ReplaceAllString(string(want), "T"), goTestTimes.ReplaceAllString(got, "T"); w != g {
			t.Errorf("%v: go test printed\n%s\nvxtest printed\n%s\nstderr %q", flags, w, g, errOut)
		}
	}
}
