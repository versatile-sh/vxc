package app_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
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
