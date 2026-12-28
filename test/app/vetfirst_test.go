package app_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestAPackageThatFailedVetIsNotLinkedAgainUntilItsSourcesChange(t *testing.T) {
	eachVetEngine(t, vetFailureIsKept)
}

func vetFailureIsKept(t *testing.T, engine string) {
	t.Helper()
	dir := repo(t)
	write(t, dir, vetFailureFixture)
	git(t, dir, "add", ".")
	git(t, dir, "commit", "-q", "-m", "vet failure fixture")
	real, err := exec.LookPath("go")
	if err != nil {
		t.Fatal(err)
	}
	shim, log := t.TempDir(), filepath.Join(t.TempDir(), "go.log")
	if err := os.WriteFile(filepath.Join(shim, "go"), []byte("#!/bin/sh\necho \"$@\" >> "+log+"\nexec "+real+" \"$@\"\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", shim+string(os.PathListSeparator)+os.Getenv("PATH"))
	stored := t.TempDir()
	again := func(pkg string) (code int, out string, linked bool) {
		before, _ := os.ReadFile(log)
		code, out, errOut := run(t, dir, "-all", "-cache", stored, "./vetted", "./good")
		after, _ := os.ReadFile(log)
		for line := range strings.Lines(strings.TrimPrefix(string(after), string(before))) {
			linked = linked || strings.HasPrefix(line, "test -c") && strings.Contains(line, pkg)
		}
		return code, vetNormalize(out + errOut), linked
	}
	code, first, linked := again("vetted")
	if code == 0 || !linked || !strings.Contains(first, "v_test.go") {
		t.Fatalf("first run: code %d, linked %v\n%s", code, linked, first)
	}
	code, second, linked := again("vetted")
	if code == 0 || linked && engine == "vxlint" || vetLines(second) != vetLines(first) {
		t.Errorf("second run: code %d, linked %v, want the same failure without a link\n%s\nfirst:\n%s", code, linked, second, first)
	}
	write(t, dir, map[string]string{"vetted/v_test.go": "package vetted\n\nimport \"testing\"\n\nfunc TestV(t *testing.T) { F() }\n"})
	if code, out, linked := again("vetted"); code != 0 || !linked {
		t.Errorf("after the fix: code %d, linked %v, want a link and a pass\n%s", code, linked, out)
	}
}

func vetReport(errOut string) string {
	report, _, _ := strings.Cut(errOut, "vxtest: ")
	return report
}

func TestPackagesThatFailedVetReportInTheOrderOfAFirstRun(t *testing.T) {
	eachVetEngine(t, func(t *testing.T, _ string) {
		t.Helper()
		const wrong = "import \"testing\"\n\nfunc TestX(t *testing.T) { t.Logf(\"%d\", \"x\") }\n"
		for _, warm := range []string{"./va", "./vb"} {
			dir := repo(t)
			write(t, dir, map[string]string{"va/a_test.go": "package va\n\n" + wrong, "vb/b_test.go": "package vb\n\n" + wrong, "vc/c_test.go": "package vc\n\nvar x int = \"\"\n"})
			git(t, dir, "add", ".")
			git(t, dir, "commit", "-q", "-m", "two vet failures and a build failure")
			_, _, want := run(t, dir, "-all", "-cache", t.TempDir(), "./va", "./vb", "./vc")
			stored := t.TempDir()
			run(t, dir, "-all", "-cache", stored, warm)
			if code, out, got := run(t, dir, "-all", "-cache", stored, "./va", "./vb", "./vc"); code == 0 || vetReport(got) != vetReport(want) {
				t.Errorf("after a run of %s: code %d\n%s\n%s\nwant:\n%s", warm, code, out, got, want)
			}
		}
	})
}

func TestARememberedVetFailureIsReportedBesideAPackageVxlintCannotVet(t *testing.T) {
	eachVetEngine(t, func(t *testing.T, _ string) {
		t.Helper()
		dir := repo(t)
		write(t, dir, map[string]string{
			"va/a_test.go":        "package va\n\nimport \"testing\"\n\nfunc TestX(t *testing.T) { t.Logf(\"%d\", \"x\") }\n",
			"plain/p_test.go":     "package plain\n\nimport \"testing\"\n\nfunc TestOK(t *testing.T) {}\n",
			"plain/foo_windows.s": "//go:build windows\n// +build windows\n\n",
		})
		git(t, dir, "add", ".")
		git(t, dir, "commit", "-q", "-m", "a vet failure and an assembly file")
		stored := t.TempDir()
		run(t, dir, "-all", "-cache", stored, "./va")
		if code, out, errOut := run(t, dir, "-all", "-cache", stored, "./va", "./plain"); code == 0 || !strings.Contains(errOut, "a_test.go:5") || strings.Contains(out+errOut, "no such file") {
			t.Errorf("code %d, want the vet failure of va\n%s\n%s", code, out, errOut)
		}
	})
}

func TestAFailureAnotherRunStoredMeanwhileIsSeen(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the waiting git command is a shell script")
	}
	dir := repo(t)
	write(t, dir, map[string]string{"red/r_test.go": "package red\n\nimport \"testing\"\n\nfunc TestRed(t *testing.T) { t.Fatal(1) }\n"})
	git(t, dir, "add", ".")
	git(t, dir, "commit", "-q", "-m", "a failing test")
	real, err := exec.LookPath("git")
	if err != nil {
		t.Fatal(err)
	}
	shim, at := t.TempDir(), t.TempDir()
	reached, goOn := filepath.Join(at, "reached"), filepath.Join(at, "go-on")
	script := "#!/bin/sh\ncase \"$*\" in *name-status*) : > " + reached + "; while [ ! -e " + goOn + " ]; do sleep 0.05; done;; esac\nexec " + real + " \"$@\"\n"
	if err := os.WriteFile(filepath.Join(shim, "git"), []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", shim+string(os.PathListSeparator)+os.Getenv("PATH"))
	stored := t.TempDir()
	type result struct {
		code int
		out  string
	}
	paused := make(chan result, 1)
	go func() {
		code, out, errOut := run(t, dir, "-since", "HEAD", "-cache", stored, "./...")
		paused <- result{code, out + errOut}
	}()
	for deadline := time.Now().Add(time.Minute); ; time.Sleep(20 * time.Millisecond) {
		if _, err := os.Stat(reached); err == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("the first run never asked git for its changes")
		}
	}
	if code, out, errOut := run(t, dir, "-all", "-cache", stored, "./red"); code == 0 {
		t.Errorf("the failing test passed\n%s\n%s", out, errOut)
	}
	if err := os.WriteFile(goOn, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if r := <-paused; r.code != 1 || !strings.Contains(r.out, "outside the selection") {
		t.Errorf("code %d, want 1 and the failure outside the selection\n%s", r.code, r.out)
	}
}
