package app_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/test/app"
)

const lonely = `package s

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestLonely(t *testing.T) {
	dir := os.Getenv("LIVE")
	mine, err := os.CreateTemp(dir, "run")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(mine.Name())
	met := false
	for range 40 {
		if live, _ := filepath.Glob(dir + "/run*"); len(live) > 1 {
			met = true
		}
		time.Sleep(20 * time.Millisecond)
	}
	if met {
		os.WriteFile(filepath.Join(dir, "met"), nil, 0o600)
		if os.Getenv("STRICT") != "" {
			t.Error("not alone")
		}
	}
}
`

func lonelyModule(t *testing.T, extra map[string]string) (dir, live string) {
	t.Helper()
	env(t)
	app.IdleMachine(t)
	dir, live = t.TempDir(), t.TempDir()
	t.Setenv("LIVE", live)
	files := map[string]string{"go.mod": "module example.com/s\n\ngo 1.22\n", "s/s_test.go": lonely, "u/u_test.go": lonely, "v/v_test.go": lonely}
	for name, body := range extra {
		files[name] = body
	}
	write(t, dir, files)
	return dir, live
}

func met(live string) bool {
	err := os.Remove(filepath.Join(live, "met"))
	return err == nil
}

func TestOverlapRunsWaitingPackagesTogetherUnlessPSaysOtherwise(t *testing.T) {
	dir, live := lonelyModule(t, nil)
	for _, tc := range []struct {
		name string
		args []string
		want bool
	}{
		{"no record yet", []string{"-all", "-cpus", "1", "-overlap", "--", "-count=1"}, false},
		{"recorded as waiting", []string{"-all", "-cpus", "1", "-overlap", "--", "-count=1"}, true},
		{"off by default", []string{"-all", "-cpus", "1", "--", "-count=1"}, false},
		{"-p is a promise", []string{"-all", "-overlap", "--", "-count=1", "-p", "1"}, false},
	} {
		code, out, errOut := run(t, dir, tc.args...)
		if got := met(live); code != 0 || got != tc.want || strings.Contains(errOut, "ran beside the 1 of -p") != tc.want {
			t.Fatalf("%s: code %d, met %v, want %v, out %q, err %q", tc.name, code, got, tc.want, out, errOut)
		}
	}
}

func TestAPackageThatFailsOnlyBesideOthersIsReportedAsFlakyAndThenKeptApart(t *testing.T) {
	dir, live := lonelyModule(t, nil)
	args := []string{"-all", "-cpus", "1", "-overlap", "--", "-count=1"}
	run(t, dir, args...)
	t.Setenv("STRICT", "1")
	code, out, errOut := run(t, dir, append(args, "-json")...)
	if !met(live) || code != 0 || !strings.Contains(errOut, "3 ran again") {
		t.Fatalf("code %d, err %q, want a pass after three second runs\n%s", code, errOut, out)
	}
	starts, passes, notes := 0, 0, 0
	for line := range strings.Lines(out) {
		var e struct{ Action, Package, Test, Output string }
		if err := json.Unmarshal([]byte(line), &e); err != nil {
			t.Fatalf("not an event: %q", line)
		}
		switch {
		case e.Action == "start":
			starts++
		case e.Action == "pass" && e.Test == "":
			passes++
		case e.Action == "fail":
			t.Errorf("a failure of the first run is reported as one: %s", line)
		case e.Test == "" && e.Output == app.FlakyPrefix+"TestLonely failed beside waiting packages and passed without them\n":
			notes++
		}
	}
	if starts != 3 || passes != 3 || notes != 3 {
		t.Fatalf("%d starts, %d passes, %d notes, want 3 of each:\n%s", starts, passes, notes, out)
	}
	for i := range 2 {
		code, out, errOut = run(t, dir, args...)
		if met(live) || code != 0 || strings.Contains(out, app.FlakyPrefix) || strings.Contains(errOut, "beside") {
			t.Fatalf("run %d after it: code %d, out %q, err %q, want the same sources kept apart", i+1, code, out, errOut)
		}
	}
}

func TestAFailureThatStaysIsReportedOnceAsWithoutOverlap(t *testing.T) {
	fails := "package w\n\nimport (\n\t\"os\"\n\t\"testing\"\n\t\"time\"\n)\n\nfunc TestFails(t *testing.T) {\n\ttime.Sleep(600 * time.Millisecond)\n\tif os.Getenv(\"STRICT\") != \"\" {\n\t\tt.Error(\"boom\")\n\t}\n}\n"
	dir, live := lonelyModule(t, map[string]string{"w/w_test.go": fails})
	args := []string{"-all", "-cpus", "1", "-overlap", "--", "-count=1"}
	run(t, dir, args...)
	if code, _, _ := run(t, dir, args...); code != 0 || !met(live) {
		t.Fatalf("code %d, want the packages together and passing", code)
	}
	t.Setenv("STRICT", "w")
	code, out, errOut := run(t, dir, args...)
	if code != 1 || strings.Count(out, "--- FAIL: TestFails") != 1 || strings.Count(out, "FAIL\texample.com/s/w") != 1 || strings.Contains(out, app.FlakyPrefix+"TestFails") || !strings.Contains(errOut, "example.com/s/w failed beside waiting packages and failed again") {
		t.Fatalf("code %d, out %q, err %q, want the failure once", code, out, errOut)
	}
}
