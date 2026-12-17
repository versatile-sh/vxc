package build_test

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/versatile-sh/vxc/test/build"
)

var layered = fixture{goVersion: "1.27", files: map[string]string{
	"d/d.go":      "package d\n\nimport (\n\t\"net/http\"\n\t\"strconv\"\n)\n\nfunc Status() string { return strconv.Itoa(http.StatusOK) }\n",
	"p/p.go":      "package p\n\nimport \"example.com/m/d\"\n\nvar P = d.Status()\n",
	"p/p_test.go": "package p\n\nimport \"testing\"\n\nfunc TestP(t *testing.T) { t.Log(P) }\n",
}, goFiles: []string{"p.go"}, testGoFiles: []string{"p_test.go"}}

func binaryOf(t *testing.T, dir string, objs *build.Objects) (size int64, output string) {
	t.Helper()
	bin, err := scheduledBuild(t, layered, dir, objs, build.Instrument{})
	if err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(bin)
	if err != nil {
		t.Fatal(err)
	}
	out, err := exec.CommandContext(t.Context(), bin, "-test.v").Output()
	if err != nil {
		t.Fatal(err)
	}
	return info.Size(), regexp.MustCompile(`\d+\.\d+s`).ReplaceAllString(string(out), "T")
}

func keptArchives(t *testing.T, objects string) int {
	t.Helper()
	found, err := filepath.Glob(filepath.Join(objects, "*", "*.a"))
	if err != nil {
		t.Fatal(err)
	}
	return len(found)
}

func TestAFirstBuildLeavesTheDependenciesToGoAndLinksTheSameBinary(t *testing.T) {
	env(t)
	t.Setenv("GOCACHE", t.TempDir())
	dir, objects := setup(t, layered), t.TempDir()
	size, output := binaryOf(t, dir, nil)
	fillGoCache(t, dir)
	if firstSize, first := binaryOf(t, dir, build.NewObjects(objects, time.Now)); firstSize != size || first != output {
		t.Fatalf("linked from the archives of go: %d bytes, prints\n%s\nfrom ours: %d bytes, prints\n%s", firstSize, first, size, output)
	}
	if n := keptArchives(t, objects); n != 3 {
		t.Errorf("the first build kept %d archives for later ones, want the dependency, the test package and the test main", n)
	}
	log := loggedGo(t)
	if againSize, again := binaryOf(t, dir, build.NewObjects(objects, time.Now)); againSize != size || again != output {
		t.Error("the second build links another binary")
	}
	if got := log(); strings.Contains(got, "-export") {
		t.Errorf("the second build asked go for archives again:\n%s", got)
	}
}

func TestAFirstBuildReportsADependencyThatDoesNotCompile(t *testing.T) {
	env(t)
	t.Setenv("GOCACHE", t.TempDir())
	dir := setup(t, layered)
	if err := os.WriteFile(filepath.Join(dir, "d", "d.go"), []byte("package d\n\nfunc Status() string { return 1 }\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	_, unlent := scheduledBuild(t, layered, dir, nil, build.Instrument{})
	_, err := scheduledBuild(t, layered, dir, build.NewObjects(t.TempDir(), time.Now), build.Instrument{})
	if err == nil || unlent == nil {
		t.Fatalf("a dependency that does not compile was built: %v, without a cache %v", err, unlent)
	}
	if errors.Is(err, build.ErrUnsupported) != errors.Is(unlent, build.ErrUnsupported) || err.Error() != unlent.Error() {
		t.Errorf("the first build reports\n%v\nwithout go's archives it is\n%v", err, unlent)
	}
}

func goThenEdit(t *testing.T, file, content string) {
	t.Helper()
	real, err := exec.LookPath("go")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	next := filepath.Join(dir, "next")
	if err := os.WriteFile(next, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	script := "#!/bin/sh\n'" + real + "' \"$@\"\ncode=$?\ncase \"$*\" in *-export*) cp '" + next + "' '" + file + "';; esac\nexit $code\n"
	if err := os.WriteFile(filepath.Join(dir, "go"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
}

func TestAnEditAfterGoAnsweredDoesNotMixArchivesThatTheLinkerRefuses(t *testing.T) {
	env(t)
	t.Setenv("GOCACHE", t.TempDir())
	dir := setup(t, layered)
	fillGoCache(t, dir)
	goThenEdit(t, filepath.Join(dir, "d", "d.go"), "package d\n\nconst Added = 7\n\nfunc Status() string { return \"edited\" }\n")
	bin, err := scheduledBuild(t, layered, dir, build.NewObjects(t.TempDir(), time.Now), build.Instrument{})
	if err != nil {
		t.Fatalf("the build mixed what go compiled before the edit with what we compiled after it: %v", err)
	}
	out, err := exec.CommandContext(t.Context(), bin, "-test.v").CombinedOutput()
	if err != nil || !strings.Contains(string(out), "edited") {
		t.Fatalf("%v\n%s", err, out)
	}
}

func fillGoCache(t *testing.T, dir string) {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), "go", "test", "-run=^$", "./...")
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
}

func TestAnEmptyGoCacheIsNotAskedWhatItHolds(t *testing.T) {
	env(t)
	t.Setenv("GOCACHE", t.TempDir())
	dir := setup(t, layered)
	log := loggedGo(t)
	binaryOf(t, dir, build.NewObjects(t.TempDir(), time.Now))
	if got := log(); strings.Contains(got, "-toolexec") {
		t.Errorf("go was asked what an empty cache holds:\n%s", got)
	}
	fillGoCache(t, dir)
	log()
	binaryOf(t, dir, build.NewObjects(t.TempDir(), time.Now))
	if got := log(); strings.Count(got, "-toolexec") != 1 {
		t.Errorf("go was not asked once what its cache holds:\n%s", got)
	}
}
