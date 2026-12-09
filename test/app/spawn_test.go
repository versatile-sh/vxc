package app_test

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/test/spawntrace"
)

var spawner = map[string]string{
	"go.mod":           "module example.com/s\n\ngo 1.22\n",
	"s/s.go":           "package s\n",
	"s/testdata/ok.sh": "exit 0\n",
	"s/s_test.go":      "package s\n\nimport (\n\t\"os/exec\"\n\t\"testing\"\n)\n\nfunc TestScript(t *testing.T) {\n\tif err := exec.Command(\"sh\", \"testdata/ok.sh\").Run(); err != nil {\n\t\tt.Fatal(err)\n\t}\n}\n",
	"q/q.go":           "package q\n",
	"q/q_test.go":      "package q\n\nimport \"testing\"\n\nfunc TestQ(t *testing.T) {}\n",
	"cmd/m/main.go":    "package main\n\nimport \"example.com/s/mdep\"\n\nfunc main() { mdep.Run() }\n",
	"mdep/mdep.go":     "package mdep\n\nfunc Run() {}\n",
}

func TestSpawnerResultIsReusedWhileWhatItsSubprocessesCanReadIsUnchanged(t *testing.T) {
	env(t)
	t.Setenv("VXTEST_SPAWNTRACE", "off")
	dir := t.TempDir()
	write(t, dir, spawner)
	git(t, dir, "init", "-q", "-b", "main")
	git(t, dir, "add", ".")
	git(t, dir, "commit", "-q", "-m", "base")
	cache := t.TempDir()
	args := []string{"-all", "-cache", cache}
	if code, out, errOut := run(t, dir, args...); code != 0 || strings.Contains(out, "(cached)") {
		t.Fatalf("first run: code %d out %q err %q", code, out, errOut)
	}
	code, out, _ := run(t, dir, args...)
	if code != 0 || !strings.Contains(out, "ok  \texample.com/s/s\t(cached)") {
		t.Fatalf("an unchanged tree must answer a spawner from the cache: code %d out %q", code, out)
	}
	const cached = "ok  \texample.com/s/s\t(cached)"
	for i := range 2 {
		write(t, dir, map[string]string{"q/q.go": fmt.Sprintf("package q\n\nvar X = %d\n", i)})
		if code, out, _ := run(t, dir, args...); code != 0 || !strings.Contains(out, cached) {
			t.Fatalf("a Go file of a package no binary links changes: the spawner must stay cached: code %d out %q", code, out)
		}
	}
	steps := []struct {
		name  string
		files map[string]string
	}{
		{"a script the subprocess runs changes", map[string]string{"s/testdata/ok.sh": "echo changed\n"}},
		{"a main package changes", map[string]string{"cmd/m/main.go": "package main\n\nimport \"example.com/s/mdep\"\n\nfunc main() { mdep.Run(); mdep.Run() }\n"}},
		{"a package a main package imports changes", map[string]string{"mdep/mdep.go": "package mdep\n\nfunc Run() { _ = 1 }\n"}},
		{"a file outside every package appears", map[string]string{"scripts/new.sh": "echo\n"}},
	}
	for _, s := range steps {
		write(t, dir, s.files)
		code, out, _ = run(t, dir, args...)
		if strings.Contains(out, cached) || strings.Contains(out, "FAIL\texample.com/s/s\t(cached)") {
			t.Fatalf("%s: the spawner must run again: code %d out %q", s.name, code, out)
		}
	}
}

var gated = map[string]string{
	"go.mod":           "module example.com/g\n\ngo 1.22\n",
	"g/g.go":           "package g\n\nconst Base = 7\n\nfunc F() int {\n\treturn Base\n}\n",
	"g/testdata/ok.sh": "exit 0\n",
	"g/g_test.go":      "package g\n\nimport (\n\t\"os\"\n\t\"os/exec\"\n\t\"testing\"\n)\n\nfunc TestScript(t *testing.T) {\n\tif F() != 7 {\n\t\tt.Fatal(F())\n\t}\n\tif os.Getenv(\"VXTEST_FIXTURE_MODE\") != \"script\" {\n\t\treturn\n\t}\n\tif err := exec.Command(\"sh\", \"testdata/ok.sh\").Run(); err != nil {\n\t\tt.Fatal(err)\n\t}\n}\n",
}

func TestASpawnerNeverReplaysThroughTheLinkedBinaryKey(t *testing.T) {
	env(t)
	t.Setenv("VXTEST_SPAWNTRACE", "off")
	dir := t.TempDir()
	write(t, dir, gated)
	git(t, dir, "init", "-q", "-b", "main")
	git(t, dir, "add", ".")
	git(t, dir, "commit", "-q", "-m", "base")
	args := []string{"-all", "-cache", t.TempDir()}
	steps := []struct {
		name, mode string
		files      map[string]string
	}{
		{"a run that starts no process", "quiet", nil},
		{"a run that starts the script", "script", nil},
		{"the script changed and a run that starts no process", "quiet", map[string]string{"g/testdata/ok.sh": "exit 1\n"}},
	}
	for _, s := range steps {
		t.Setenv("VXTEST_FIXTURE_MODE", s.mode)
		write(t, dir, s.files)
		if code, out, errOut := run(t, dir, args...); code != 0 {
			t.Fatalf("%s: code %d out %q err %q", s.name, code, out, errOut)
		}
	}
	t.Setenv("VXTEST_FIXTURE_MODE", "script")
	if code, out, _ := run(t, dir, args...); code != 1 || !strings.Contains(out, "FAIL\texample.com/g/g") || strings.Contains(out, "(cached)") {
		t.Fatalf("the script its subprocess runs now fails: the same linked binary must not replay the pass an untraced run stored: code %d out %q", code, out)
	}
}

var traced = map[string]string{
	"go.mod":                "module example.com/s\n\ngo 1.22\n",
	"s/s.go":                "package s\n",
	"s/testdata/ok.sh":      "exit 0\n",
	"s/s_test.go":           "package s\n\nimport (\n\t\"os/exec\"\n\t\"testing\"\n)\n\nfunc TestScript(t *testing.T) {\n\tif err := exec.Command(\"sh\", \"testdata/ok.sh\").Run(); err != nil {\n\t\tt.Fatal(err)\n\t}\n}\n",
	"t/t.go":                "package t\n",
	"t/testdata/other.sh":   "exit 0\n",
	"t/t_test.go":           "package t\n\nimport (\n\t\"os/exec\"\n\t\"testing\"\n)\n\nfunc TestScript(t *testing.T) {\n\tif err := exec.Command(\"sh\", \"testdata/other.sh\").Run(); err != nil {\n\t\tt.Fatal(err)\n\t}\n}\n",
	"r/r.go":                "package r\n",
	"r/r_test.go":           "package r\n\nimport (\n\t\"os/exec\"\n\t\"testing\"\n)\n\nfunc TestRun(t *testing.T) {\n\tif err := exec.Command(\"go\", \"run\", \"../cmd/tool\").Run(); err != nil {\n\t\tt.Fatal(err)\n\t}\n}\n",
	"cmd/tool/main.go":      "package main\n\nfunc main() {}\n",
	"cmd/unrelated/main.go": "package main\n\nfunc main() {}\n",
	"docs/note.txt":         "note\n",
}

func TestSpawnerIsKeyedByTheFilesItsSubprocessesRead(t *testing.T) {
	env(t)
	if _, err := spawntrace.Run(exec.Command("true"), nil); testing.Short() || errors.Is(err, spawntrace.ErrUnsupported) {
		t.Skip("ptrace unavailable here")
	}
	dir := t.TempDir()
	write(t, dir, traced)
	git(t, dir, "init", "-q", "-b", "main")
	git(t, dir, "add", ".")
	git(t, dir, "commit", "-q", "-m", "base")
	args := []string{"-all", "-cache", t.TempDir()}
	pkgs := []string{"example.com/s/s", "example.com/s/t", "example.com/s/r"}
	rerun := func() map[string]bool {
		code, out, errOut := run(t, dir, args...)
		if code != 0 {
			t.Fatalf("code %d out %q err %q", code, out, errOut)
		}
		ran := map[string]bool{}
		for _, p := range pkgs {
			ran[p] = !strings.Contains(out, "ok  \t"+p+"\t(cached)")
		}
		return ran
	}
	if ran := rerun(); !ran[pkgs[0]] || !ran[pkgs[1]] || !ran[pkgs[2]] {
		t.Fatalf("first run must run every spawner: %v", ran)
	}
	if ran := rerun(); ran[pkgs[0]] || ran[pkgs[1]] || ran[pkgs[2]] {
		t.Fatalf("an unchanged tree must stay cached: %v", ran)
	}
	steps := []struct {
		name  string
		files map[string]string
		ran   []string
	}{
		{"a file no subprocess reads", map[string]string{"docs/note.txt": "changed\n"}, nil},
		{"the Go source of a main package no subprocess reads", map[string]string{"cmd/unrelated/main.go": "package main\n\nfunc main() { _ = 1 }\n"}, nil},
		{"a script one spawner runs", map[string]string{"s/testdata/ok.sh": "echo changed\n"}, []string{pkgs[0]}},
		{"a script none runs", map[string]string{"s/testdata/unused.sh": "echo\n"}, nil},
		{"the main package a spawner builds and runs", map[string]string{"cmd/tool/main.go": "package main\n\nfunc main() { _ = 1 }\n"}, []string{pkgs[2]}},
	}
	for _, s := range steps {
		write(t, dir, s.files)
		ran := rerun()
		for _, p := range pkgs {
			if ran[p] != slices.Contains(s.ran, p) {
				t.Fatalf("%s: %s ran %v, want %v (all %v)", s.name, p, ran[p], slices.Contains(s.ran, p), ran)
			}
		}
	}
	write(t, dir, map[string]string{"s/s_test.go": "package s\n\nimport \"testing\"\n\nfunc TestScript(t *testing.T) { t.Fatal(\"injected\") }\n"})
	code, out, _ := run(t, dir, args...)
	if code != 1 || !strings.Contains(out, "FAIL\texample.com/s/s") {
		t.Fatalf("an injected failure in a spawner must fail the run: code %d out %q", code, out)
	}
	write(t, dir, map[string]string{"s/s_test.go": traced["s/s_test.go"]})
	if ran := rerun(); ran[pkgs[0]] || ran[pkgs[1]] || ran[pkgs[2]] {
		t.Fatalf("the repaired spawner has the content of its stored pass: every result stays cached: %v", ran)
	}
}

func TestSubprocessRuleLeavesOutATestBinaryThatCannotStartAProcess(t *testing.T) {
	env(t)
	files := map[string]string{}
	for k, v := range spawner {
		files[k] = v
	}
	files["i/i.go"] = "package i\n\nimport \"os/exec\"\n\nvar Err = exec.ErrNotFound\n"
	files["i/i_test.go"] = "package i\n\nimport \"testing\"\n\nfunc TestI(t *testing.T) { _ = Err }\n"
	files["w/w_test.go"] = "package w\n\nimport (\n\t\"os\"\n\t\"os/exec\"\n\t\"testing\"\n)\n\nfunc TestW(t *testing.T) {\n\tif os.Getenv(\"VX_SPAWN_NEVER_SET\") != \"\" {\n\t\t_ = exec.Command(\"true\").Run()\n\t}\n}\n"
	dir := t.TempDir()
	write(t, dir, files)
	git(t, dir, "init", "-q", "-b", "main")
	git(t, dir, "add", ".")
	git(t, dir, "commit", "-q", "-m", "base")
	args := []string{"-cache", t.TempDir()}
	if code, _, errOut := run(t, dir, append([]string{"-all"}, args...)...); code != 0 {
		t.Fatalf("first run: code %d err %q", code, errOut)
	}
	write(t, dir, map[string]string{"mdep/mdep.go": "package mdep\n\nfunc Run() { _ = 1 }\n"})
	code, out, errOut := run(t, dir, append([]string{"-since", "HEAD", "-dry-run"}, args...)...)
	got := lines(out)
	if code != 0 || !slices.Contains(got, "example.com/s/s") || slices.Contains(got, "example.com/s/i") || slices.Contains(got, "example.com/s/w") {
		t.Fatalf("a package that can start a process stays selected and one that cannot is left out: code %d out %q err %q", code, out, errOut)
	}
}

func TestAnInertSpawnerIsCachedOnTheFirstRerun(t *testing.T) {
	env(t)
	if _, err := spawntrace.Run(exec.Command("true"), nil); testing.Short() || errors.Is(err, spawntrace.ErrUnsupported) {
		t.Skip("ptrace unavailable here")
	}
	dir := t.TempDir()
	write(t, dir, map[string]string{
		"go.mod":      "module example.com/s\n\ngo 1.22\n",
		"i/i.go":      "package i\n\nimport \"os/exec\"\n\nvar Err = exec.ErrNotFound\n",
		"i/i_test.go": "package i\n\nimport \"testing\"\n\nfunc TestI(t *testing.T) { _ = Err }\n",
	})
	git(t, dir, "init", "-q", "-b", "main")
	git(t, dir, "add", ".")
	git(t, dir, "commit", "-q", "-m", "base")
	args := []string{"-all", "-cache", t.TempDir()}
	if code, out, errOut := run(t, dir, args...); code != 0 || strings.Contains(out, "(cached)") {
		t.Fatalf("first run: code %d out %q err %q", code, out, errOut)
	}
	if code, out, errOut := run(t, dir, args...); code != 0 || !strings.Contains(out, "ok  \texample.com/s/i\t(cached)") {
		t.Fatalf("a test binary that cannot start a process must answer the first rerun from the cache: code %d out %q err %q", code, out, errOut)
	}
}

func TestASummaryHitNeedsNoStoredOutputAndAJSONHitWithoutItRunsAgain(t *testing.T) {
	env(t)
	dir := t.TempDir()
	write(t, dir, map[string]string{
		"go.mod":      "module example.com/s\n\ngo 1.22\n",
		"q/q.go":      "package q\n",
		"q/q_test.go": "package q\n\nimport \"testing\"\n\nfunc TestQ(t *testing.T) {}\n",
	})
	git(t, dir, "init", "-q", "-b", "main")
	git(t, dir, "add", ".")
	git(t, dir, "commit", "-q", "-m", "base")
	cache := t.TempDir()
	args := []string{"-all", "-cache", cache}
	if code, out, errOut := run(t, dir, args...); code != 0 || strings.Contains(out, "(cached)") {
		t.Fatalf("first run: code %d out %q err %q", code, out, errOut)
	}
	removed := 0
	entries, _ := filepath.Glob(filepath.Join(cache, "??", "*"))
	for _, e := range entries {
		if b, err := os.ReadFile(e); err == nil && bytes.HasPrefix(b, []byte(`{"Time":`)) {
			if err := os.Remove(e); err != nil {
				t.Fatal(err)
			}
			removed++
		}
	}
	if removed == 0 {
		t.Fatal("removed no raw output entry, want the output of the run stored apart from its summary")
	}
	if code, out, errOut := run(t, dir, args...); code != 0 || !strings.Contains(out, "ok  \texample.com/s/q\t(cached)") {
		t.Fatalf("a quiet rerun must answer from the summary entry alone: code %d out %q err %q", code, out, errOut)
	}
	code, out, errOut := run(t, dir, append(args, "--", "-json")...)
	if code != 0 || strings.Contains(out, "(cached)") || !strings.Contains(out, `"Action":"pass"`) {
		t.Fatalf("a -json rerun whose output is gone must run the package again: code %d out %q err %q", code, out, errOut)
	}
}

func TestAFailingTracedTestRunsOnceAndKeepsItsFailure(t *testing.T) {
	env(t)
	if _, err := spawntrace.Run(exec.Command("true"), nil); testing.Short() || errors.Is(err, spawntrace.ErrUnsupported) {
		t.Skip("ptrace unavailable here")
	}
	counter := filepath.Join(t.TempDir(), "runs")
	t.Setenv("VXTEST_COUNTER", counter)
	dir := t.TempDir()
	write(t, dir, map[string]string{
		"go.mod": "module example.com/f\n\ngo 1.22\n",
		"f/f.go": "package f\n",
		"f/f_test.go": "package f\n\nimport (\n\t\"os\"\n\t\"os/exec\"\n\t\"testing\"\n)\n\nfunc TestFails(t *testing.T) {\n\t_ = exec.Command(\"true\").Run()\n" +
			"\tfh, err := os.OpenFile(os.Getenv(\"VXTEST_COUNTER\"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)\n\tif err != nil {\n\t\tt.Fatal(err)\n\t}\n\t_, _ = fh.WriteString(\"x\\n\")\n\t_ = fh.Close()\n\tt.Fatal(\"red\")\n}\n",
	})
	git(t, dir, "init", "-q", "-b", "main")
	git(t, dir, "add", ".")
	git(t, dir, "commit", "-q", "-m", "base")
	code, out, errOut := run(t, dir, "-all", "-cache", t.TempDir())
	if code == 0 || !strings.Contains(out, "FAIL") {
		t.Fatalf("code %d out %q err %q: the failure must reach the caller", code, out, errOut)
	}
	if b, err := os.ReadFile(counter); err != nil || string(b) != "x\n" {
		t.Fatalf("the failing test ran %q times (err %v), want once", b, err)
	}
}
