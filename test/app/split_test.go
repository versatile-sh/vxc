package app_test

import (
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/versatile-sh/vxc/test/app"
	"github.com/versatile-sh/vxc/test/cost"
)

const sleeper = "package s\n\nimport (\n\t\"os\"\n\t\"strconv\"\n\t\"testing\"\n\t\"time\"\n)\n\n" +
	"func note() {\n\tf, _ := os.OpenFile(os.Getenv(\"PIDS\"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)\n\tf.WriteString(strconv.Itoa(os.Getpid()) + \"\\n\")\n\tf.Close()\n}\n\n" +
	"func TestA(t *testing.T) { note(); time.Sleep(600 * time.Millisecond) }\n\n" +
	"func TestB(t *testing.T) { note(); time.Sleep(600 * time.Millisecond) }\n"

func pids(t *testing.T, file string) int {
	t.Helper()
	raw, _ := os.ReadFile(file)
	seen := map[string]bool{}
	for _, p := range strings.Fields(string(raw)) {
		seen[p] = true
	}
	_ = os.Remove(file)
	return len(seen)
}

func TestSplitRunsASlowPackageInSeveralProcessesWithTheSameOutcomes(t *testing.T) {
	env(t)
	dir := t.TempDir()
	write(t, dir, map[string]string{"go.mod": "module example.com/s\n\ngo 1.22\n", "s/s.go": "package s\n", "s/s_test.go": sleeper})
	file := filepath.Join(t.TempDir(), "pids")
	t.Setenv("PIDS", file)
	args := []string{"-all", "-split", "2", "--", "-count=1", "-json"}
	_, first, _ := run(t, dir, args...)
	if n := pids(t, file); n != 1 {
		t.Fatalf("first run: %d processes, want the package whole", n)
	}
	code, second, errOut := run(t, dir, args...)
	if n := pids(t, file); code != 0 || n != 2 {
		t.Fatalf("second run: code %d, %d processes, err %q", code, n, errOut)
	}
	for _, want := range []string{`"Action":"pass","Package":"example.com/s/s","Test":"TestA"`, `"Action":"pass","Package":"example.com/s/s","Test":"TestB"`} {
		if !strings.Contains(first, want) || !strings.Contains(second, want) {
			t.Fatalf("missing %s\nwhole: %s\nsplit: %s", want, first, second)
		}
	}
	if got := strings.Count(second, `"Test":""`) + strings.Count(second, `"Action":"pass","Package":"example.com/s/s","Elapsed"`); got != 1 {
		t.Fatalf("the split run has %d package results: %s", got, second)
	}
}

func TestSplitFallsBackToTheWholePackageWhenAPartFails(t *testing.T) {
	env(t)
	dir := t.TempDir()
	failing := strings.Replace(sleeper, "func TestB(t *testing.T) { note();", "func TestB(t *testing.T) { note(); t.Error(\"boom\");", 1)
	write(t, dir, map[string]string{"go.mod": "module example.com/s\n\ngo 1.22\n", "s/s.go": "package s\n", "s/s_test.go": sleeper})
	file := filepath.Join(t.TempDir(), "pids")
	t.Setenv("PIDS", file)
	args := []string{"-all", "-split", "2", "--", "-count=1"}
	run(t, dir, args...)
	if n := pids(t, file); n != 1 {
		t.Fatalf("first run: %d processes, want the package whole", n)
	}
	write(t, dir, map[string]string{"s/s_test.go": failing})
	code, out, _ := run(t, dir, args...)
	if n := pids(t, file); code != 1 || n != 3 || !strings.Contains(out, "--- FAIL: TestB") || strings.Contains(out, "--- FAIL: TestA") {
		t.Fatalf("second run: code %d, %d processes (want two parts and the whole rerun), out %q", code, n, out)
	}
	code, out, _ = run(t, dir, args...)
	if n := pids(t, file); code != 1 || n != 1 || !strings.Contains(out, "--- FAIL: TestB") {
		t.Fatalf("third run: code %d, %d processes (want the package whole), out %q", code, n, out)
	}
}

func autoSleeper() string {
	body := sleeper
	for _, n := range []string{"C", "D"} {
		body += "\nfunc Test" + n + "(t *testing.T) { note(); time.Sleep(600 * time.Millisecond) }\n"
	}
	return body
}

func TestSplitIsAutomaticForAPackageThatWaitsAndNoteSaysSo(t *testing.T) {
	env(t)
	dir := t.TempDir()
	write(t, dir, map[string]string{"go.mod": "module example.com/s\n\ngo 1.22\n", "s/s.go": "package s\n", "s/s_test.go": autoSleeper()})
	file := filepath.Join(t.TempDir(), "pids")
	t.Setenv("PIDS", file)
	args := []string{"-all", "-split=auto", "--", "-count=1"}
	ageSources()
	_, _, errOut := run(t, dir, args...)
	if n := pids(t, file); n != 1 || strings.Contains(errOut, "split across") {
		t.Fatalf("first run: %d processes, err %q, want the package whole", n, errOut)
	}
	code, _, errOut := run(t, dir, args...)
	if n := pids(t, file); code != 0 || n < 2 || !strings.Contains(errOut, "split across") || !strings.Contains(errOut, "-split=0") {
		t.Fatalf("second run: code %d, %d processes, err %q", code, n, errOut)
	}
}

func TestSplitIsOffByDefaultForAWaitingPackage(t *testing.T) {
	env(t)
	dir := t.TempDir()
	write(t, dir, map[string]string{"go.mod": "module example.com/s\n\ngo 1.22\n", "s/s.go": "package s\n", "s/s_test.go": autoSleeper()})
	file := filepath.Join(t.TempDir(), "pids")
	t.Setenv("PIDS", file)
	args := []string{"-all", "--", "-count=1"}
	run(t, dir, args...)
	pids(t, file)
	code, _, errOut := run(t, dir, args...)
	if n := pids(t, file); code != 0 || n != 1 || strings.Contains(errOut, "split across") {
		t.Fatalf("second run: code %d, %d processes, err %q", code, n, errOut)
	}
}

const ordered = "package s\n\nimport (\n\t\"fmt\"\n\t\"os\"\n\t\"testing\"\n\t\"time\"\n)\n\n" +
	"func TestZ(t *testing.T) { note(); t.Log(\"z\"); time.Sleep(300 * time.Millisecond) }\n\n" +
	"func TestSub(t *testing.T) {\n\tnote()\n\tfor _, n := range []string{\"one\", \"two\"} {\n\t\tt.Run(n, func(t *testing.T) { fmt.Println(\"in\", n); time.Sleep(200 * time.Millisecond) })\n\t}\n}\n\n" +
	"func TestSkipped(t *testing.T) { t.Skip(\"later\") }\n\n" +
	"func TestA(t *testing.T) { note(); time.Sleep(600 * time.Millisecond) }\n\n" +
	"func Example() {\n\tfmt.Println(\"hello\")\n\t// Output: hello\n}\n\n" +
	"func note() {\n\tf, _ := os.OpenFile(os.Getenv(\"PIDS\"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)\n\tfmt.Fprintln(f, os.Getpid())\n\tf.Close()\n}\n"

var seconds = regexp.MustCompile(`\d+\.\d+s`)

func splitRepo(t *testing.T, src string) (dir, pidfile string) {
	t.Helper()
	env(t)
	dir = t.TempDir()
	write(t, dir, map[string]string{"go.mod": "module example.com/s\n\ngo 1.22\n", "s/s.go": "package s\n", "s/s_test.go": src})
	pidfile = filepath.Join(t.TempDir(), "pids")
	t.Setenv("PIDS", pidfile)
	return dir, pidfile
}

func TestASplitRunPrintsWhatTheWholeRunPrints(t *testing.T) {
	dir, file := splitRepo(t, ordered)
	_, whole, _ := run(t, dir, "-all", "--", "-count=1", "-v")
	pids(t, file)
	code, split, errOut := run(t, dir, "-all", "-split", "3", "--", "-count=1", "-v")
	if n := pids(t, file); code != 0 || n != 3 {
		t.Fatalf("code %d, %d processes, err %q", code, n, errOut)
	}
	if w, s := seconds.ReplaceAllString(whole, "Xs"), seconds.ReplaceAllString(split, "Xs"); w != s {
		t.Fatalf("whole:\n%s\nsplit:\n%s", w, s)
	}
}

func TestASplitPassIsCachedForSplitRunsOnly(t *testing.T) {
	dir, file := splitRepo(t, ordered)
	run(t, dir, "-all", "--", "-count=1")
	pids(t, file)
	for i, tc := range []struct {
		split  string
		cached bool
		want   int
	}{{"2", false, 2}, {"2", true, 0}, {"0", false, 1}, {"0", true, 0}} {
		code, out, _ := run(t, dir, "-all", "-split", tc.split)
		if n := pids(t, file); code != 0 || n != tc.want || strings.Contains(out, "(cached)") != tc.cached {
			t.Fatalf("run %d (-split %s): code %d, %d processes, want %d, out %q", i, tc.split, code, n, tc.want, out)
		}
	}
}

func TestATestThatFailsOnlyWhenSplitIsNamedAndItsPackageStaysWhole(t *testing.T) {
	body := strings.Replace(sleeper, "func TestA(t *testing.T) { note();", "var ready bool\n\nfunc TestA(t *testing.T) { note(); ready = true;", 1)
	body = strings.Replace(body, "func TestB(t *testing.T) { note();", "func TestB(t *testing.T) {\n\tnote()\n\tif !ready {\n\t\tt.Fatal(\"needs TestA\")\n\t}\n", 1)
	dir, file := splitRepo(t, body)
	args := []string{"-all", "-split", "2", "--", "-count=1"}
	run(t, dir, args...)
	pids(t, file)
	code, out, errOut := run(t, dir, args...)
	if n := pids(t, file); code != 0 || n != 3 || !strings.Contains(out, "ok  \t") || !strings.Contains(errOut, "TestB failed only with the package split") {
		t.Fatalf("second run: code %d, %d processes, out %q, err %q", code, n, out, errOut)
	}
	for range 2 {
		code, _, errOut = run(t, dir, args...)
		if n := pids(t, file); code != 0 || n != 1 || strings.Contains(errOut, "split") {
			t.Fatalf("later run: code %d, %d processes (want the package whole), err %q", code, n, errOut)
		}
	}
}

func TestPartsShareTheWorkersWithTheOtherPackages(t *testing.T) {
	env(t)
	dir, live := t.TempDir(), t.TempDir()
	t.Setenv("LIVE", live)
	body := "package s\n\nimport (\n\t\"os\"\n\t\"path/filepath\"\n\t\"strconv\"\n\t\"testing\"\n\t\"time\"\n)\n\n" +
		"func hold(t *testing.T) {\n\tmine := filepath.Join(os.Getenv(\"LIVE\"), strconv.Itoa(os.Getpid()))\n\tos.WriteFile(mine, nil, 0o600)\n\tdefer os.Remove(mine)\n\tfor range 6 {\n\t\tif l, _ := os.ReadDir(os.Getenv(\"LIVE\")); len(l) > 2 {\n\t\t\tt.Errorf(\"%d processes at once\", len(l))\n\t\t}\n\t\ttime.Sleep(100 * time.Millisecond)\n\t}\n}\n\n"
	for _, n := range []string{"A", "B", "C", "D"} {
		body += "func Test" + n + "(t *testing.T) { hold(t) }\n\n"
	}
	write(t, dir, map[string]string{"go.mod": "module example.com/s\n\ngo 1.22\n", "s/s_test.go": body, "u/u_test.go": body, "v/v_test.go": body})
	args := []string{"-all", "-split", "4", "-procs", "2", "--", "-count=1"}
	for i := range 2 {
		if code, out, errOut := run(t, dir, args...); code != 0 || strings.Contains(errOut, "split across") != (i == 1) || strings.Contains(errOut, "failed") {
			t.Fatalf("run %d: code %d, out %q, err %q", i, code, out, errOut)
		}
	}
}

func TestASplitRunNearTheTimeoutRunsWhole(t *testing.T) {
	dir, file := splitRepo(t, strings.ReplaceAll(sleeper, "600 * time.Millisecond", "wait()")+"\nfunc wait() time.Duration {\n\tif os.Getenv(\"SLOW\") != \"\" {\n\t\treturn 1600 * time.Millisecond\n\t}\n\treturn 600 * time.Millisecond\n}\n")
	args := []string{"-all", "-split", "2", "--", "-count=1", "-timeout", "3s"}
	run(t, dir, args...)
	pids(t, file)
	t.Setenv("SLOW", "1")
	code, out, errOut := run(t, dir, args...)
	if n := pids(t, file); code != 1 || n != 3 || !strings.Contains(out, "panic: test timed out after 3s") || !strings.Contains(errOut, "near -timeout") {
		t.Fatalf("code %d, %d processes (want two parts and the whole rerun), out %q, err %q", code, n, out, errOut)
	}
}

const waiting = "package s\n\nimport (\n\t\"os\"\n\t\"strconv\"\n\t\"testing\"\n\t\"time\"\n)\n\n" +
	"func note() {\n\tf, _ := os.OpenFile(os.Getenv(\"PIDS\"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)\n\tf.WriteString(strconv.Itoa(os.Getpid()) + \"\\n\")\n\tf.Close()\n}\n\n" +
	"func slow(t *testing.T) { note(); time.Sleep(600 * time.Millisecond) }\n"

func four(extra string) string {
	body := waiting
	for _, n := range []string{"A", "B", "C", "D"} {
		body += "\nfunc Test" + n + "(t *testing.T) { slow(t) }\n"
	}
	return body + extra
}

func ageSources() { time.Sleep(100 * time.Millisecond) }

func autoRun(t *testing.T, dir, pidfile string, more ...string) (code, processes int, out, errOut string) {
	t.Helper()
	ageSources()
	code, out, errOut = run(t, dir, append([]string{"-all", "-split=auto", "--", "-count=1"}, more...)...)
	return code, pids(t, pidfile), out, errOut
}

func topResults(out string) map[string]int {
	got := map[string]int{}
	for _, m := range regexp.MustCompile(`(?m)^--- (PASS|FAIL|SKIP): (\w+) `).FindAllStringSubmatch(out, -1) {
		got[m[1]+" "+m[2]]++
	}
	return got
}

func TestAutoSplitsOnlyWhatPassedWholeAsItIsNow(t *testing.T) {
	dir, file := splitRepo(t, four("\nfunc TestReads(t *testing.T) {\n\tos.ReadFile(\"data\")\n\tos.Getenv(\"MODE\")\n}\n"))
	write(t, dir, map[string]string{"s/data": "one"})
	if code, n, out, errOut := autoRun(t, dir, file); code != 0 || n != 1 {
		t.Fatalf("first run: code %d, %d processes, out %q, err %q", code, n, out, errOut)
	}
	for _, step := range []struct {
		name   string
		change func()
	}{
		{"an edited test", func() {
			write(t, dir, map[string]string{"s/s_test.go": four("\nfunc TestReads(t *testing.T) {\n\tos.ReadFile(\"data\")\n\tos.Getenv(\"MODE\")\n\tslow(t)\n}\n")})
		}},
		{"an edited file that a test reads", func() { write(t, dir, map[string]string{"s/data": "two"}) }},
		{"a variable that a test reads", func() { t.Setenv("MODE", "other") }},
	} {
		if code, n, out, errOut := autoRun(t, dir, file); code != 0 || n < 2 {
			t.Fatalf("before %s: code %d, %d processes, out %q, err %q, want it split", step.name, code, n, out, errOut)
		}
		step.change()
		if code, n, out, errOut := autoRun(t, dir, file); code != 0 || n != 1 {
			t.Fatalf("after %s: code %d, %d processes, out %q, err %q, want it whole", step.name, code, n, out, errOut)
		}
	}
	if code, n, _, _ := autoRun(t, dir, file, "-short"); code != 0 || n != 1 {
		t.Fatalf("with another flag: code %d, %d processes, want it whole", code, n)
	}
}

func TestATestThatFailsOnlyAfterAnotherFailsAlsoUnderAuto(t *testing.T) {
	spoil := "\nvar spoiled bool\n\nfunc TestE(t *testing.T) { spoiled = true }\n\nfunc TestLate(t *testing.T) {\n\tif spoiled && os.Getenv(\"DEPENDS\") != \"\" {\n\t\tt.Error(\"TestE ran before\")\n\t}\n}\n"
	dir, file := splitRepo(t, four(spoil))
	autoRun(t, dir, file)
	if code, n, _, _ := autoRun(t, dir, file); code != 0 || n < 2 {
		t.Fatalf("code %d, %d processes, want a split run", code, n)
	}
	t.Setenv("DEPENDS", "1")
	for i := range 2 {
		if code, n, out, errOut := autoRun(t, dir, file); code != 1 || n != 1 || !strings.Contains(out, "--- FAIL: TestLate") {
			t.Fatalf("run %d: code %d, %d processes, out %q, err %q, want the failure go test shows", i, code, n, out, errOut)
		}
	}
}

func TestTestsThatNeedEachOtherPassNamedAndAreNeverSplitAgain(t *testing.T) {
	need := "\nvar ready bool\n\nfunc TestE(t *testing.T) { ready = true; slow(t) }\n\nfunc TestLate(t *testing.T) {\n\tif !ready {\n\t\tHOW\n\t}\n\tslow(t)\n}\n"
	for how, code1 := range map[string]string{"fails": `t.Error("TestE did not run before")`, "panics": `panic("TestE did not run before")`, "exits": `os.Exit(3)`} {
		t.Run(how, func(t *testing.T) {
			dir, file := splitRepo(t, four(strings.Replace(need, "HOW", code1, 1)))
			autoRun(t, dir, file)
			code, n, out, errOut := autoRun(t, dir, file, "-json")
			if code != 0 || n < 3 || strings.Contains(out, `"Action":"fail"`) || !strings.Contains(errOut, "it is never split again") || strings.Count(out, app.FlakyPrefix) != 1 {
				t.Fatalf("code %d, %d processes, out %s, err %q, want the pass of the whole run and one line that names the test", code, n, out, errOut)
			}
			if how != "exits" && !strings.Contains(out, app.FlakyPrefix+"TestLate failed with its package split and passed with it whole") {
				t.Fatalf("out %s, want TestLate named", out)
			}
			write(t, dir, map[string]string{"s/more_test.go": "package s\n"})
			for i := range 3 {
				if code, n, out, errOut = autoRun(t, dir, file); code != 0 || n != 1 || strings.Contains(errOut+out, "split") {
					t.Fatalf("run %d after it: code %d, %d processes, out %q, err %q, want it whole and silent", i, code, n, out, errOut)
				}
			}
		})
	}
}

func TestASplitThatFailsWhereTheWholeRunFailsTooShowsTheWholeRun(t *testing.T) {
	for how, line := range map[string]string{"fails": `t.Error("down")`, "panics": `panic("down")`, "in a goroutine": `go func() { panic("down") }(); time.Sleep(time.Second)`} {
		t.Run(how, func(t *testing.T) {
			flag := filepath.Join(t.TempDir(), "down")
			dir, file := splitRepo(t, four("\nfunc TestE(t *testing.T) {\n\tslow(t)\n\tif _, err := os.Stat(\""+flag+"\"); err == nil {\n\t\t"+line+"\n\t}\n}\n"))
			autoRun(t, dir, file)
			if err := os.WriteFile(flag, nil, 0o600); err != nil {
				t.Fatal(err)
			}
			code, n, out, errOut := autoRun(t, dir, file)
			if code != 1 || n < 3 || !strings.Contains(out, "FAIL\texample.com/s/s") || !strings.Contains(errOut, "failed again run whole") {
				t.Fatalf("code %d, %d processes, out %q, err %q, want the failure of the whole run", code, n, out, errOut)
			}
		})
	}
}

func TestTheSameTestsRunOnceSplitAlsoWithParallelOnesAndAfterOneIsAddedOrRemoved(t *testing.T) {
	extra := "\nfunc TestP(t *testing.T) { t.Parallel(); slow(t) }\n\nfunc TestQ(t *testing.T) {\n\tt.Parallel()\n\tfor _, n := range []string{\"x\", \"y\"} {\n\t\tt.Run(n, func(t *testing.T) { t.Parallel(); slow(t) })\n\t}\n}\n"
	dir, file := splitRepo(t, four(extra))
	names := []string{"TestA", "TestB", "TestC", "TestD", "TestP", "TestQ"}
	for _, step := range []struct {
		name, src string
		want      []string
	}{
		{"as recorded", four(extra), names},
		{"one added", four(extra + "\nfunc TestNew(t *testing.T) { slow(t) }\n"), append([]string{"TestNew"}, names...)},
		{"one removed", strings.Replace(four(extra), "\nfunc TestB(t *testing.T) { slow(t) }\n", "", 1), slices.DeleteFunc(slices.Clone(names), func(n string) bool { return n == "TestB" })},
	} {
		write(t, dir, map[string]string{"s/s_test.go": step.src})
		_, whole, _ := run(t, dir, "-all", "--", "-count=1", "-v")
		pids(t, file)
		code, split, errOut := run(t, dir, "-all", "-split=3", "--", "-count=1", "-v")
		if n := pids(t, file); code != 0 || n != 3 {
			t.Fatalf("%s: code %d, %d processes, err %q", step.name, code, n, errOut)
		}
		got, reference := topResults(split), topResults(whole)
		if len(got) != len(step.want) || !maps.Equal(got, reference) {
			t.Errorf("%s: split %v, whole %v", step.name, got, reference)
		}
		for _, n := range step.want {
			if got["PASS "+n] != 1 {
				t.Errorf("%s: %s passed %d times", step.name, n, got["PASS "+n])
			}
		}
	}
}

func TestThePassOfASplitRunIsNoneOfAWholeRun(t *testing.T) {
	dir, file := splitRepo(t, four(""))
	args := []string{"-all", "-split=4", "--", "-count=1"}
	run(t, dir, args...)
	pids(t, file)
	write(t, dir, map[string]string{"s/s_test.go": four("\nvar edited = 1\n")})
	if code, _, _ := run(t, dir, args...); code != 0 || pids(t, file) < 2 {
		t.Fatal("no split run with -split=4 after an edit")
	}
	if code, n, _, _ := autoRun(t, dir, file); code != 0 || n != 1 {
		t.Fatalf("code %d, %d processes: auto took the pass of the split run for one of the whole package", code, n)
	}
}

func TestTheReportOfASplitIsWrittenOnlyForARunThatSplit(t *testing.T) {
	dir, file := splitRepo(t, four(""))
	report := filepath.Join(t.TempDir(), "split.json")
	args := []string{"-all", "-split=auto", "-split-report", report, "--", "-count=1"}
	ageSources()
	run(t, dir, args...)
	if _, err := os.Stat(report); !os.IsNotExist(err) || pids(t, file) != 1 {
		t.Fatalf("a report of a run that split nothing (%v)", err)
	}
	run(t, dir, args...)
	raw, err := os.ReadFile(report)
	if err != nil || !strings.Contains(string(raw), `"schema":"vxtest.split/1"`) || !strings.Contains(string(raw), `"package":"example.com/s/s","processes":`) {
		t.Fatalf("report %s (%v)", raw, err)
	}
}

func TestAutoLeavesAPackageWholeThatWritesWhatItReadsUntilItStops(t *testing.T) {
	dir, file := splitRepo(t, four("\nfunc TestE(t *testing.T) {\n\tos.ReadFile(\"kept\")\n\tif os.Getenv(\"READS_ONLY\") == \"\" {\n\t\tos.WriteFile(\"kept\", []byte(\"same\"), 0o600)\n\t}\n}\n"))
	write(t, dir, map[string]string{"s/kept": "same"})
	for i, want := range []bool{false, false, false, false, true} {
		if i == 3 {
			t.Setenv("READS_ONLY", "1")
		}
		if code, n, out, errOut := autoRun(t, dir, file); code != 0 || (n > 1) != want {
			t.Fatalf("run %d: code %d, %d processes, out %q, err %q, want it split: %v", i, code, n, out, errOut, want)
		}
	}
}

func TestPartsThatWriteTheSamePathAreServedOnlyWhenTheyLeaveItAsTheyFoundIt(t *testing.T) {
	both := "\nfunc touch(t *testing.T, next func([]byte) []byte) {\n\tb, _ := os.ReadFile(\"kept\")\n\tif len(b) > 6 {\n\t\tt.Fatal(\"too many runs\")\n\t}\n\tslow(t)\n\tos.WriteFile(\"kept.tmp\"+strconv.Itoa(os.Getpid()), next(b), 0o600)\n\tos.Rename(\"kept.tmp\"+strconv.Itoa(os.Getpid()), \"kept\")\n}\n" +
		"\nfunc TestE(t *testing.T) { touch(t, next) }\n\nfunc TestF(t *testing.T) { touch(t, next) }\n\nfunc next(b []byte) []byte { return NEXT }\n"
	for name, c := range map[string]struct {
		next   string
		served bool
	}{"as found": {"b", true}, "a counter": {"append(b, 'x')", false}} {
		t.Run(name, func(t *testing.T) {
			dir, file := splitRepo(t, waiting+strings.Replace(both, "NEXT", c.next, 1))
			write(t, dir, map[string]string{"s/kept": "x"})
			run(t, dir, "-all", "--", "-count=1")
			pids(t, file)
			served, failed := false, false
			for i := range 8 {
				ageSources()
				code, out, errOut := run(t, dir, "-all", "-split=2")
				if n := pids(t, file); i == 0 && n != 2 {
					t.Fatalf("code %d, %d processes, out %q, err %q, want two at once", code, n, out, errOut)
				}
				served, failed = served || strings.Contains(out, "(cached)"), failed || code != 0
			}
			if served != c.served || failed == c.served {
				t.Fatalf("served %v, failed %v: want a pass served only where go test passes again", served, failed)
			}
			e, _ := cost.Open(os.Getenv("VXTEST_CACHE"), dir).Get("example.com/s/s")
			if !slices.Contains(e.Rewrites, "s/kept") {
				t.Fatalf("the book lost the path that the parts write: %+v", e)
			}
		})
	}
}
