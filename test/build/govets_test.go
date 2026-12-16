package build_test

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/versatile-sh/vxc/test/build"
)

var wrapped = fixture{goVersion: "1.27", files: map[string]string{
	"w/w.go":      "package w\n\nimport \"fmt\"\n\nfunc Logf(format string, args ...any) string { return fmt.Sprintf(format, args...) }\n",
	"d/d.go":      "package d\n\nimport (\n\t\"net/http\"\n\n\t\"example.com/m/w\"\n)\n\nvar Status = http.StatusOK\n\nfunc Infof(format string, args ...any) string { return w.Logf(format, args...) }\n",
	"p/p.go":      "package p\n\nimport \"example.com/m/d\"\n\nvar P = d.Status\n",
	"p/p_test.go": "package p\n\nimport (\n\t\"testing\"\n\n\t\"example.com/m/d\"\n)\n\nfunc TestP(t *testing.T) {\n\tt.Log(d.Infof(\"%d\", \"no number\"))\n\tt.Logf(\"%s\")\n}\n",
}, goFiles: []string{"p.go"}, testGoFiles: []string{"p_test.go"}}

func vetOutcome(t *testing.T, dir, vetDir string, objs *build.Objects) (output string, fromGo int) {
	t.Helper()
	environ, pkg := env(t), fixturePackage(wrapped, dir)
	in := build.Instrument{Vet: &build.Vet{Flags: []string{"-printf"}, Explicit: true, Dir: vetDir, Now: time.Now}}
	src, err := build.SourceOfTest(t.Context(), pkg.Dir, environ, in, []build.Package{pkg})
	if err != nil {
		t.Fatal(err)
	}
	b, err := build.ResolveScheduledFrom(t.Context(), pkg.Dir, environ, in, []build.Package{pkg}, objs, src)
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	err = build.Build(t.Context(), build.Request{Package: pkg, Binary: filepath.Join(t.TempDir(), "p.test"), Work: t.TempDir(), Env: environ, Instrument: in, Batch: b, Objects: objs})
	if vet, ok := errors.AsType[*build.VetError](err); ok {
		facts, _ := b.VetFromGo()
		return vet.Output, facts
	}
	t.Fatalf("got %v, want the findings of vet", err)
	return "", 0
}

func TestAFirstBuildTakesTheVetFactsOfGoAndFindsTheSame(t *testing.T) {
	env(t)
	t.Setenv("GOCACHE", t.TempDir())
	dir := setup(t, wrapped)
	own, none := vetOutcome(t, dir, t.TempDir(), nil)
	if none != 0 {
		t.Fatalf("%d facts came from a GOCACHE go never vetted for", none)
	}
	cmd := exec.CommandContext(t.Context(), "go", "test", "-vet=printf", "-run=^$", "./...")
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err == nil {
		t.Fatalf("go test reports nothing, the findings of this test are none:\n%s", out)
	}
	objects, vetDir := t.TempDir(), t.TempDir()
	first, taken := vetOutcome(t, dir, vetDir, build.NewObjects(objects, time.Now))
	if taken < 50 {
		t.Errorf("%d packages have their vet facts from go, want the closure of net/http", taken)
	}
	if first != own {
		t.Errorf("with the facts of go vet reports\n%s\nwith its own\n%s", first, own)
	}
	again, _ := vetOutcome(t, dir, vetDir, build.NewObjects(objects, time.Now))
	if again != own {
		t.Errorf("the next run reports\n%s\nwant\n%s", again, own)
	}
}

func TestAFirstBuildStartsNoVetWhereGoTestHadFoundNothing(t *testing.T) {
	env(t)
	t.Setenv("GOCACHE", t.TempDir())
	dir := setup(t, layered)
	in := build.Instrument{Vet: &build.Vet{Flags: []string{"-printf"}, Explicit: true, Dir: t.TempDir(), Now: time.Now}}
	cleanPackages := func(objects string) int {
		t.Helper()
		environ, pkg := env(t), fixturePackage(layered, dir)
		src, err := build.SourceOfTest(t.Context(), pkg.Dir, environ, in, []build.Package{pkg})
		if err != nil {
			t.Fatal(err)
		}
		objs := build.NewObjects(objects, time.Now)
		b, err := build.ResolveScheduledFrom(t.Context(), pkg.Dir, environ, in, []build.Package{pkg}, objs, src)
		if err != nil {
			t.Fatal(err)
		}
		defer b.Close()
		if err := build.Build(t.Context(), build.Request{Package: pkg, Binary: filepath.Join(t.TempDir(), "p.test"), Work: t.TempDir(), Env: environ, Instrument: in, Batch: b, Objects: objs}); err != nil {
			t.Fatal(err)
		}
		_, clean := b.VetFromGo()
		return clean
	}
	cmd := exec.CommandContext(t.Context(), "go", "test", "-vet=printf", "-run=^$", "./...")
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if n := cleanPackages(t.TempDir()); n != 1 {
		t.Errorf("%d packages were known to have no findings, want the tested one", n)
	}
	if err := os.WriteFile(filepath.Join(dir, "p", "p.go"), []byte("package p\n\nimport \"example.com/m/d\"\n\nvar P = d.Status() + \"edited\"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if n := cleanPackages(t.TempDir()); n != 0 {
		t.Errorf("%d packages were taken as vetted after an edit go test has not seen", n)
	}
}
