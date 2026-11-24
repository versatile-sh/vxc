package cover_test

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/versatile-sh/vxc/kit/load"
	"github.com/versatile-sh/vxc/test/cover"
	"github.com/versatile-sh/vxc/test/gitdiff"
)

type world struct {
	root  string
	files map[string]string
	pkgs  []*load.Package
}

func newWorld(t *testing.T, files map[string]string) *world {
	t.Helper()
	w := &world{root: t.TempDir(), files: map[string]string{}}
	for name, body := range files {
		w.set(t, name, body)
	}
	return w
}

func (w *world) set(t *testing.T, name, body string) {
	t.Helper()
	p := filepath.Join(w.root, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(p), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	w.files[name] = body
}

func (w *world) pkg(path, name, dir string, imports ...*load.Package) *load.Package {
	p := &load.Package{ImportPath: path, Name: name, Dir: filepath.Join(w.root, dir), Imported: imports}
	w.pkgs = append(w.pkgs, p)
	return p
}

func (w *world) testMain(tested *load.Package, imports ...*load.Package) {
	w.pkgs = append(w.pkgs, &load.Package{ImportPath: tested.ImportPath + ".test", Name: "main", Imported: append([]*load.Package{tested}, imports...)})
}

func (w *world) key(tested string) string {
	var tree gitdiff.Tree
	tree.Root = w.root
	for name, body := range w.files {
		tree.Files = append(tree.Files, gitdiff.File{Path: name, Sum: fmt.Sprint(len(body), body)})
	}
	sortFiles(tree.Files)
	return cover.New(tree, w.pkgs).Key(tested)
}

func sortFiles(f []gitdiff.File) {
	for i := 1; i < len(f); i++ {
		for j := i; j > 0 && f[j].Path < f[j-1].Path; j-- {
			f[j], f[j-1] = f[j-1], f[j]
		}
	}
}

func base() map[string]string {
	return map[string]string{
		"go.mod":          "module m\n",
		"s/s.go":          "package s\n",
		"s/s_test.go":     "package s\n",
		"lib/lib.go":      "package lib\n",
		"app/main.go":     "package main\n",
		"appdep/dep.go":   "package appdep\n",
		"dead/dead.go":    "package dead\n",
		"s/testdata/x.sh": "echo\n",
	}
}

func standard(w *world) (s *load.Package) {
	lib := w.pkg("m/lib", "lib", "lib")
	s = w.pkg("m/s", "s", "s", lib)
	w.testMain(s)
	dep := w.pkg("m/appdep", "appdep", "appdep")
	w.pkg("m/app", "main", "app", dep)
	w.pkg("m/dead", "dead", "dead")
	return s
}

func changes(t *testing.T, w *world, name, body string) bool {
	t.Helper()
	before := w.key("m/s")
	w.set(t, name, body)
	return w.key("m/s") != before
}

func TestKeyIgnoresTheGoSourceOfAPackageNoBinaryLinks(t *testing.T) {
	w := newWorld(t, base())
	standard(w)
	if changes(t, w, "dead/dead.go", "package dead\n\nvar X = 1\n") {
		t.Fatal("a package outside every closure must not move the key")
	}
	if !changes(t, w, "dead/notes.txt", "new\n") {
		t.Fatal("a non-Go file in that package still moves the key")
	}
}

func TestKeyFollowsTheGoSourceTheTestBinaryLinks(t *testing.T) {
	w := newWorld(t, base())
	standard(w)
	for _, name := range []string{"s/s.go", "lib/lib.go"} {
		if !changes(t, w, name, "package x\n\nvar X = 1\n") {
			t.Fatalf("%s is in the test closure and must move the key", name)
		}
	}
}

func TestKeyFollowsTheGoSourceOfAnyMainPackageClosure(t *testing.T) {
	w := newWorld(t, base())
	standard(w)
	for _, name := range []string{"app/main.go", "appdep/dep.go"} {
		if !changes(t, w, name, "package x\n\nvar X = 1\n") {
			t.Fatalf("%s is built into a main package and must move the key", name)
		}
	}
}

func TestKeyFollowsEveryNonGoFile(t *testing.T) {
	w := newWorld(t, base())
	standard(w)
	for _, name := range []string{"s/testdata/x.sh", "go.mod", "go.sum", "scripts/run.sh", "dead/data.json"} {
		if !changes(t, w, name, "changed "+name+"\n") {
			t.Fatalf("%s must move the key", name)
		}
	}
}

func TestKeyFollowsGoFilesNoLoadedPackageOwns(t *testing.T) {
	files := base()
	files["tools/gen/gen.go"] = "package gen\n"
	files["s/testdata/helper.go"] = "package main\n"
	w := newWorld(t, files)
	standard(w)
	for _, name := range []string{"tools/gen/gen.go", "s/testdata/helper.go"} {
		if !changes(t, w, name, "package gen\n\nvar X = 1\n") {
			t.Fatalf("%s is in no loaded package and must move the key", name)
		}
	}
}

func TestKeyCoversTheWholeTreeWhenAMainPackageIsOutsideTheLoad(t *testing.T) {
	files := base()
	files["cmd/tool/main.go"] = "package main\n"
	w := newWorld(t, files)
	standard(w)
	if !changes(t, w, "dead/dead.go", "package dead\n\nvar X = 1\n") {
		t.Fatal("an unloaded main package may link any package: the key covers the whole tree")
	}
}

func TestKeySkipsGoFilesThatCannotBeAMainPackage(t *testing.T) {
	files := base()
	files["cmd/tool/main_test.go"] = "package main\n"
	files["cmd/tool/testdata/main.go"] = "package main\n"
	files["cmd/_x/main.go"] = "package main\n"
	files["cmd/lib/lib.go"] = "package lib\n"
	w := newWorld(t, files)
	standard(w)
	if changes(t, w, "dead/dead.go", "package dead\n\nvar X = 1\n") {
		t.Fatal("test files, testdata, underscore directories and non-main packages do not make a main package")
	}
}

func TestKeyCoversTheWholeTreeWhenAGoFileCannotBeParsed(t *testing.T) {
	files := base()
	files["cmd/odd/odd.go"] = "not go at all\n"
	w := newWorld(t, files)
	standard(w)
	if !changes(t, w, "dead/dead.go", "package dead\n\nvar X = 1\n") {
		t.Fatal("an unreadable package clause is unclassifiable: the key covers the whole tree")
	}
}

func TestKeyCoversTheWholeTreeWhenAMainPackageHasALoadError(t *testing.T) {
	w := newWorld(t, base())
	standard(w)
	for _, p := range w.pkgs {
		if p.Name == "main" && p.ImportPath == "m/app" {
			p.Err = fmt.Errorf("broken")
		}
	}
	if !changes(t, w, "dead/dead.go", "package dead\n\nvar X = 1\n") {
		t.Fatal("a main package that failed to load has an unknown closure")
	}
}

func TestKeyCoversTheWholeTreeWhenTheTestClosureHasALoadError(t *testing.T) {
	w := newWorld(t, base())
	s := standard(w)
	s.Imported[0].Err = fmt.Errorf("broken")
	if !changes(t, w, "dead/dead.go", "package dead\n\nvar X = 1\n") {
		t.Fatal("a broken import leaves the closure unknown")
	}
}

func TestKeyCoversTheWholeTreeForATestBinaryTheLoadDoesNotHold(t *testing.T) {
	w := newWorld(t, base())
	standard(w)
	before := w.key("m/unknown")
	w.set(t, "dead/dead.go", "package dead\n\nvar X = 1\n")
	if w.key("m/unknown") == before {
		t.Fatal("a spawner with no loaded test binary is keyed by the whole tree")
	}
}

func TestKeyIsStableAndDependsOnEachFileSum(t *testing.T) {
	w := newWorld(t, base())
	standard(w)
	first := w.key("m/s")
	if w.key("m/s") != first {
		t.Fatal("the key must be deterministic")
	}
	w.set(t, "s/testdata/x.sh", "echo 2\n")
	other := w.key("m/s")
	w.set(t, "s/testdata/x.sh", "echo\n")
	if w.key("m/s") == other {
		t.Fatal("restoring a file restores the key")
	}
}
