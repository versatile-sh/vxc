package app_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const countingTest = "package k\n\nimport (\n\t\"os\"\n\t\"testing\"\n)\n\nfunc TestK(t *testing.T) {\n\tf, err := os.OpenFile(os.Getenv(\"RUNS\"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)\n\tif err != nil {\n\t\tt.Fatal(err)\n\t}\n\tdefer f.Close()\n\tif _, err := f.WriteString(\"run\\n\"); err != nil {\n\t\tt.Fatal(err)\n\t}\n}\n"

func TestNoCacheRerunsEveryTestWithoutGoTest(t *testing.T) {
	dir := repo(t)
	write(t, dir, map[string]string{"k/k.go": "package k\n", "k/k_test.go": countingTest})
	git(t, dir, "add", ".")
	git(t, dir, "commit", "-q", "-m", "counting")
	runs := filepath.Join(t.TempDir(), "runs")
	t.Setenv("RUNS", runs)
	cmd := exec.CommandContext(t.Context(), "go", "test", "-count=1", "./a", "./k")
	cmd.Dir = dir
	want, _ := cmd.Output()
	if err := os.Remove(runs); err != nil {
		t.Fatal(err)
	}
	calls := goSpy(t)
	for i := range 2 {
		code, got, errOut := run(t, dir, "-all", "-no-cache", "./a", "./k")
		if w, g := goTestTimes.ReplaceAllString(string(want), "T"), goTestTimes.ReplaceAllString(got, "T"); code != 0 || w != g {
			t.Fatalf("run %d: code %d\ngo test -count=1:\n%s\nvxtest -no-cache:\n%s\nstderr %q", i, code, w, g, errOut)
		}
		if strings.Contains(got, "(cached)") {
			t.Fatalf("run %d served a cached result: %s", i, got)
		}
	}
	if spawned, _ := goTestCalls(t, calls); len(spawned) > 0 {
		t.Fatalf("vxtest -no-cache ran go test: %q", spawned)
	}
	b, err := os.ReadFile(runs)
	if err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(string(b), "run\n"); n != 2 {
		t.Fatalf("TestK ran %d times over two -no-cache runs, want 2", n)
	}
}
