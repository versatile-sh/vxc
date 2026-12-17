package app_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestNativeBuildResolvesTheExportGraphOncePerRunAcrossLinkBatches(t *testing.T) {
	dir := repo(t)
	write(t, dir, map[string]string{
		"go.mod":        "module example.com/m\n\ngo 1.24\n",
		"a/x/x.go":      "package x\n",
		"a/x/x_test.go": "package x\n\nimport \"testing\"\n\nfunc TestA(t *testing.T) {}\n",
		"b/x/x.go":      "package x\n",
		"b/x/x_test.go": "package x\n\nimport \"testing\"\n\nfunc TestB(t *testing.T) {}\n",
		"c/x/x.go":      "package x\n",
		"c/x/x_test.go": "package x\n\nimport \"testing\"\n\nfunc TestC(t *testing.T) {}\n",
	})
	git(t, dir, "add", ".")
	git(t, dir, "commit", "-q", "-m", "three packages sharing a binary name")
	log := goShim(t, dir)
	code, out, errOut := run(t, dir, "-all", "-build", "native", "-cache", t.TempDir(), "--", "-count=1")
	if code != 0 {
		t.Fatalf("code %d\n%s\n%s", code, out, errOut)
	}
	b, _ := os.ReadFile(log)
	exports := 0
	for line := range strings.Lines(string(b)) {
		if strings.HasPrefix(line, "test ") {
			t.Errorf("spawned go test: %q", line)
		}
		if strings.HasPrefix(line, "list ") && strings.Contains(line, " -export") {
			exports++
		}
	}
	if exports != 1 {
		t.Errorf("go list -export ran %d times, want 1 (batches must share one resolution):\n%s", exports, b)
	}
}

func TestSpawnLogIgnoresGoSpawnsOfOtherDirectories(t *testing.T) {
	dir := repo(t)
	log := goShim(t, dir)
	stray := t.TempDir()
	for _, d := range []string{stray, dir} {
		cmd := exec.Command("go", "env", "GOROOT")
		cmd.Dir = d
		if err := cmd.Run(); err != nil {
			t.Fatal(err)
		}
	}
	b, err := os.ReadFile(log)
	if err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(string(b), "env GOROOT"); n != 1 {
		t.Errorf("shim logged %d spawns, want only the one inside the repository:\n%s", n, b)
	}
}

func TestExportGraphIsResolvedOnceInEveryOfSeveralBackToBackRuns(t *testing.T) {
	for i := range 3 {
		dir := repo(t)
		write(t, dir, map[string]string{
			"go.mod":        "module example.com/m\n\ngo 1.24\n",
			"a/x/x.go":      "package x\n",
			"a/x/x_test.go": "package x\n\nimport \"testing\"\n\nfunc TestA(t *testing.T) {}\n",
			"b/x/x.go":      "package x\n",
			"b/x/x_test.go": "package x\n\nimport \"testing\"\n\nfunc TestB(t *testing.T) {}\n",
		})
		git(t, dir, "add", ".")
		git(t, dir, "commit", "-q", "-m", "two packages sharing a binary name")
		log := goShim(t, dir)
		if code, out, errOut := run(t, dir, "-all", "-build", "native", "-cache", t.TempDir(), "--", "-count=1"); code != 0 {
			t.Fatalf("run %d: code %d\n%s\n%s", i, code, out, errOut)
		}
		b, _ := os.ReadFile(log)
		if n := strings.Count(string(b), " -export"); n != 1 {
			t.Errorf("run %d: go list -export ran %d times, want 1:\n%s", i, n, b)
		}
	}
}

const asksAboutModuleFiles = "list -e -deps -test -buildvcs=false "

func TestScheduledBuildLoadsTheGraphWithoutGoListOrAGoTest(t *testing.T) {
	dir := repo(t)
	write(t, dir, map[string]string{
		"go.mod":      "module example.com/m\n\ngo 1.24\n",
		"a/a.go":      "package a\n\nfunc A() int { return 1 }\n",
		"a/a_test.go": "package a\n\nimport \"testing\"\n\nfunc TestA(t *testing.T) { if A() != 1 { t.Fatal() } }\n",
		"a/x_test.go": "package a_test\n\nimport (\n\t\"testing\"\n\n\t\"example.com/m/a\"\n)\n\nfunc TestX(t *testing.T) { _ = a.A() }\n",
		"b/b.go":      "package b\n\nimport \"example.com/m/a\"\n\nvar B = a.A()\n",
		"b/b_test.go": "package b\n\nimport \"testing\"\n\nfunc TestB(t *testing.T) { if B != 1 { t.Fatal() } }\n",
	})
	git(t, dir, "add", ".")
	git(t, dir, "commit", "-q", "-m", "two packages")
	log := goShim(t)
	cache := t.TempDir()
	for _, later := range []bool{false, true} {
		if later {
			write(t, dir, map[string]string{"a/a.go": "package a\n\nfunc A() int { return 2 - 1 }\n"})
		}
		code, out, errOut := run(t, dir, "-all", "-build", "scheduled", "-cache", cache, "--", "-count=1")
		if code != 0 {
			t.Fatalf("code %d\n%s\n%s", code, out, errOut)
		}
		b, err := os.ReadFile(log)
		if err != nil && !os.IsNotExist(err) {
			t.Fatal(err)
		}
		_ = os.Remove(log)
		asked, judged := 0, 0
		for line := range strings.Lines(string(b)) {
			switch {
			case strings.HasPrefix(line, "list ") && strings.Contains(line, "-toolexec=") && !later:
				asked++
			case strings.HasPrefix(line, asksAboutModuleFiles) && !later:
				judged++
			case strings.HasPrefix(line, "test "), strings.HasPrefix(line, "list "):
				t.Errorf("later run %v: spawned %q", later, line)
			}
		}
		if asked > 1 {
			t.Errorf("the first run asked go %d times what its cache holds, want once", asked)
		}
		if !later && judged != 1 {
			t.Errorf("the first run asked go %d times about the module files, want once", judged)
		}
	}
}

func settlingDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	t.Cleanup(func() {
		for range 50 {
			if os.RemoveAll(dir) == nil {
				return
			}
			time.Sleep(100 * time.Millisecond)
		}
		t.Errorf("%s did not settle", dir)
	})
	return dir
}

func TestAScheduledRunAsksGoAtMostOnceWhatItsCacheHoldsWithOrWithoutAWorkspace(t *testing.T) {
	dir := repo(t)
	write(t, dir, map[string]string{
		"go.mod":      "module example.com/m\n\ngo 1.24\n",
		"a/a.go":      "package a\n\nimport \"strings\"\n\nfunc A() int { return len(strings.ToUpper(\"a\")) }\n",
		"a/a_test.go": "package a\n\nimport \"testing\"\n\nfunc TestA(t *testing.T) { if A() != 1 { t.Fatal() } }\n",
	})
	work := filepath.Join(t.TempDir(), "go.work")
	if err := os.WriteFile(work, []byte("go 1.24\n\ngodebug http2client=0\n\nuse "+dir+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, work string
		filled     bool
		want       int
	}{
		{"empty cache", "off", false, 0},
		{"empty cache, workspace", work, false, 0},
		{"filled cache", "off", true, 1},
		{"filled cache, workspace", work, true, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("GOWORK", tc.work)
			t.Setenv("GOCACHE", settlingDir(t))
			t.Setenv("VXTEST_OBJECT_CACHE", t.TempDir())
			if tc.filled {
				cmd := exec.CommandContext(t.Context(), "go", "test", "./...")
				cmd.Dir = dir
				if out, err := cmd.CombinedOutput(); err != nil {
					t.Fatalf("%v\n%s", err, out)
				}
			}
			log := goShim(t)
			if code, out, errOut := run(t, dir, "-all", "-build", "scheduled", "-cache", t.TempDir(), "--", "-count=1"); code != 0 {
				t.Fatalf("code %d\n%s\n%s", code, out, errOut)
			}
			raw, err := os.ReadFile(log)
			if err != nil && !os.IsNotExist(err) {
				t.Fatal(err)
			}
			if got := strings.Count(string(raw), " -toolexec="); got != tc.want {
				t.Errorf("go was asked %d times what its cache holds, want %d:\n%s", got, tc.want, raw)
			}
		})
	}
}

func TestScheduledBuildLoadsTheGraphOfAWorkspaceWithoutGoList(t *testing.T) {
	dir := repo(t)
	write(t, dir, map[string]string{
		"go.work":     "go 1.24\n\ngodebug default=go1.24\n\nuse (\n\t.\n\t./two\n)\n",
		"go.mod":      "module example.com/m\n\ngo 1.24\n\nrequire example.com/two v0.0.0\n",
		"a/a.go":      "package a\n\nimport \"example.com/two\"\n\nfunc A() int { return two.Two() - 1 }\n",
		"a/a_test.go": "package a\n\nimport \"testing\"\n\nfunc TestA(t *testing.T) { if A() != 1 { t.Fatal() } }\n",
		"two/go.mod":  "module example.com/two\n\ngo 1.23\n",
		"two/two.go":  "package two\n\nfunc Two() int { return 2 }\n",
	})
	t.Setenv("GOWORK", "")
	t.Setenv("GOCACHE", t.TempDir())
	log := goShim(t)
	if code, out, errOut := run(t, dir, "-all", "-build", "scheduled", "-cache", t.TempDir(), "./a/...", "--", "-count=1"); code != 0 {
		t.Fatalf("code %d\n%s\n%s", code, out, errOut)
	}
	raw, err := os.ReadFile(log)
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	got := "\n" + string(raw)
	if strings.Count(got, "\n"+asksAboutModuleFiles) != 1 {
		t.Errorf("go was not asked once about the module files:\n%s", raw)
	}
	if got = strings.ReplaceAll(got, "\n"+asksAboutModuleFiles, "\njudged "); strings.Contains(got, "\nlist ") || strings.Contains(got, "\ntest ") {
		t.Errorf("go was asked for the graph of the workspace:\n%s", raw)
	}
}
