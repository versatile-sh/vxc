package app

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/kit/load"
)

const libSource = `package lib

import "os/exec"

var Missing = exec.ErrNotFound

func Idle() int { return 1 }

func Spawn() error { return exec.Command("true").Run() }

type Runner struct{ cmd *exec.Cmd }

func (r *Runner) Go() error { return r.cmd.Start() }

type Plain struct{}

func (Plain) Go() int { return 2 }
`

const holderSource = `package holder

import "os/exec"

type Holder struct{ c exec.Cmd }

func (h *Holder) Go() error { h.c.Path = "true"; return h.c.Run() }
`

func testSource(pkg, body string) string {
	return "package " + pkg + "\n\nimport (\n\t\"testing\"\n\n\t\"example.com/s/lib\"\n)\n\nfunc Test(t *testing.T) { " + body + " }\n"
}

func TestAnchoredBinaryIsInertUntilAFunctionThatMakesACommandIsLinked(t *testing.T) {
	dir := t.TempDir()
	files := map[string]string{
		"go.mod":                  "module example.com/s\n\ngo 1.22\n",
		"lib/lib.go":              libSource,
		"holder/holder.go":        holderSource,
		"idle/idle_test.go":       testSource("idle", "_ = lib.Idle(); _ = lib.Plain{}.Go(); _ = lib.Missing"),
		"spawn/spawn_test.go":     testSource("spawn", "_ = lib.Spawn()"),
		"pointer/pointer_test.go": testSource("pointer", "_ = (&lib.Runner{}).Go()"),
		"value/value_test.go":     "package value\n\nimport (\n\t\"testing\"\n\n\t\"example.com/s/holder\"\n)\n\nfunc Test(t *testing.T) { _ = (&holder.Holder{}).Go() }\n",
		"own/own_test.go":         "package own\n\nimport (\n\t\"os/exec\"\n\t\"testing\"\n)\n\nfunc Test(t *testing.T) { _ = exec.Command(\"true\").Run() }\n",
	}
	for name, body := range files {
		p := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	a := anchors{}
	a.file(prefix("example.com/s/lib"), filepath.Join(dir, "lib", "lib.go"))
	a.file(prefix("example.com/s/holder"), filepath.Join(dir, "holder", "holder.go"))
	a.file(prefix("example.com/s/own"), filepath.Join(dir, "own", "own_test.go"))
	for _, c := range []struct {
		pkg   string
		inert bool
	}{{"idle", true}, {"spawn", false}, {"pointer", true}, {"value", false}, {"own", false}} {
		bin := filepath.Join(dir, c.pkg+".test")
		cmd := exec.Command("go", "test", "-c", "-ldflags=-s -w", "-o", bin, "./"+c.pkg)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("go test -c %s: %v\n%s", c.pkg, err, out)
		}
		if got := a.inert(bin); got != c.inert {
			t.Errorf("%s: inert %v, want %v", c.pkg, got, c.inert)
		}
	}
}

func TestExecNameFollowsTheGoCommandOnVersionElements(t *testing.T) {
	for path, want := range map[string]string{
		"example.com/m/web/api/v1": "v1",
		"example.com/m/api/v2":     "api",
		"example.com/m/api/v0":     "v0",
		"example.com/m/api/v10":    "api",
		"example.com/m/api/vx":     "vx",
		"example.com/m/api":        "api",
		"v2":                       "v2",
	} {
		if got := execName(path); got != want {
			t.Errorf("execName(%q) = %q, want %q", path, got, want)
		}
	}
}

func TestAnchorsStayConservativeOnUnparsableSource(t *testing.T) {
	dir := t.TempDir()
	broken := filepath.Join(dir, "broken.go")
	if err := os.WriteFile(broken, []byte("package p\n\nfunc (\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	a := anchors{}
	a.file("q", broken)
	if !a["q.init"] || !a["q.glob."] {
		t.Fatalf("unparsable file not kept conservative: %v", a)
	}
}

func TestReachableIsTheImportClosureOfTheRoots(t *testing.T) {
	c := &load.Package{ImportPath: "c"}
	b := &load.Package{ImportPath: "b", Imported: []*load.Package{c}}
	a := &load.Package{ImportPath: "a", Imported: []*load.Package{b, b}}
	var got []string
	for _, p := range reachable([]*load.Package{a, b}) {
		got = append(got, p.ImportPath)
	}
	if want := "a b c"; strings.Join(got, " ") != want {
		t.Fatalf("reachable = %q, want %q", strings.Join(got, " "), want)
	}
}
