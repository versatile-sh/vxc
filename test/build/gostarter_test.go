package build_test

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/versatile-sh/vxc/test/build"
)

var startsGo = fixture{name: "starts go", goVersion: "1.27", files: map[string]string{
	"p/p.go": "package p\n\nimport \"strings\"\n\nfunc P() string { return strings.ToUpper(\"v0\") }\n",
	"p/p_test.go": `package p

import (
	"os/exec"
	"testing"
)

func TestGo(t *testing.T) {
	out, err := exec.Command("go", "build", "-x", "-o", "/dev/null", "./cmd").CombinedOutput()
	if err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	t.Logf("go printed:\n%s", out)
}
`,
	"p/cmd/main.go": "package main\n\nimport \"example.com/m/p\"\n\nfunc main() { println(p.P()) }\n",
	"q/q.go":        "package q\n\nimport \"example.com/m/p\"\n\nfunc Q() string { return p.P() }\n",
	"q/q_test.go":   "package q\n\nimport \"testing\"\n\nfunc TestQ(t *testing.T) { t.Log(Q()) }\n",
}, goFiles: []string{"p.go"}, testGoFiles: []string{"p_test.go"}}

func compiledByTheTest(t *testing.T, out string) []string {
	t.Helper()
	var pkgs []string
	for line := range strings.Lines(out) {
		if !strings.Contains(line, "/compile") || strings.Contains(line, "-V=full") {
			continue
		}
		if _, rest, ok := strings.Cut(line, " -p "); ok {
			pkgs = append(pkgs, strings.Fields(rest)[0])
		}
	}
	return pkgs
}

func buildStarter(t *testing.T, dir, objects string) (p, q string) {
	t.Helper()
	environ, pkg, objs := env(t), fixturePackage(startsGo, dir), build.NewObjects(objects, time.Now)
	in := build.Instrument{KeepDebug: true}
	other := pkg
	other.ImportPath, other.Dir = "example.com/m/q", filepath.Join(dir, "q")
	other.GoFiles, other.TestGoFiles = []string{"q.go"}, []string{"q_test.go"}
	b, err := build.ResolveScheduled(t.Context(), pkg.Dir, environ, in, []build.Package{pkg, other}, objs)
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	bins := t.TempDir()
	for _, r := range []build.Package{pkg, other} {
		bin := filepath.Join(bins, filepath.Base(r.Dir)+".test")
		if err := build.Build(t.Context(), build.Request{Package: r, Binary: bin, Work: t.TempDir(), Env: environ, Instrument: in, Batch: b, Objects: objs}); err != nil {
			t.Fatal(err)
		}
	}
	return filepath.Join(bins, "p.test"), filepath.Join(bins, "q.test")
}

func TestAGoCommandStartedByATestFindsItsPackageCompiled(t *testing.T) {
	t.Setenv("GOCACHE", t.TempDir())
	dir, objects := setup(t, startsGo), t.TempDir()
	buildStarter(t, dir, objects)
	src := strings.ReplaceAll(startsGo.files["p/p.go"], "v0", "v1")
	if err := os.WriteFile(filepath.Join(dir, "p", "p.go"), []byte(src), 0o600); err != nil {
		t.Fatal(err)
	}
	p, q := buildStarter(t, dir, objects)
	cmd := exec.Command(p, "-test.v=true")
	cmd.Dir = filepath.Join(dir, "p")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	if got := compiledByTheTest(t, string(out)); len(got) != 1 || got[0] != "main" {
		t.Errorf("the go command of the test compiled %v, want only its own main package", got)
	}
	quiet := strings.ReplaceAll(startsGo.files["p/p_test.go"], `exec.Command("go"`, `exec.Command("g"+"o"`)
	if err := os.WriteFile(filepath.Join(dir, "p", "p_test.go"), []byte(quiet), 0o600); err != nil {
		t.Fatal(err)
	}
	_, own := buildStarter(t, dir, t.TempDir())
	ours, err := os.ReadFile(own)
	if err != nil {
		t.Fatal(err)
	}
	if theirs, err := os.ReadFile(q); err != nil || !bytes.Equal(ours, theirs) {
		t.Errorf("the test binary of a dependent differs when go compiled its import (%d and %d bytes): %v", len(ours), len(theirs), err)
	}
}
