package differ

import (
	"go/ast"
	"go/build"
	"go/token"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/parser/goast"
)

func stdFiles(tb testing.TB, dirs ...string) map[string][]byte {
	tb.Helper()
	out := map[string][]byte{}
	for _, dir := range dirs {
		root := filepath.Join(build.Default.GOROOT, "src", dir)
		err := filepath.WalkDir(root, func(path string, e os.DirEntry, err error) error {
			if err != nil || e.IsDir() || !strings.HasSuffix(path, ".go") {
				return err
			}
			src, err := os.ReadFile(path)
			out[path] = src
			return err
		})
		if err != nil {
			tb.Fatal(err)
		}
	}
	return out
}

func TestStandardLibrarySampleMatchesGoParser(t *testing.T) {
	var d Differ
	for path, src := range stdFiles(t, "go", "cmd/compile/internal/syntax", "internal/types/testdata/check") {
		if class, diff := d.Compare(path, src); !class.Explained() {
			t.Errorf("%s: %s: %s", path, class, diff)
		}
		if class, diff := d.CompareLazy(path, src); !class.Explained() {
			t.Errorf("%s: lazy: %s: %s", path, class, diff)
		}
		if class, diff := d.CompareOnDemand(path, src); !class.Explained() {
			t.Errorf("%s: on demand: %s: %s", path, class, diff)
		}
	}
}

const sample = `// Package p is a sample.
package p

import (
	"fmt" // line comment
	x "strings"
)

// T is a type.
type T[P any, Q ~int | string] struct {
	a, b int ` + "`json:\"a\"`" + `
	*fmt.Stringer
}

var v = map[string][]int{"a": {1, 2}}

func (t *T[P, Q]) M(a ...int) (r int) { return len(a) }
`

func TestComparisonSeesADifference(t *testing.T) {
	var d Differ
	if class, diff := d.Compare("p.go", []byte(sample)); class != Equal {
		t.Fatalf("sample: %s: %s", class, diff)
	}
	f, err := d.p.Parse([]byte(sample))
	if err != nil {
		t.Fatal(err)
	}
	for _, mutate := range []func(*ast.File){
		func(g *ast.File) { g.Name.Name = "q" },
		func(g *ast.File) { g.Decls[1].(*ast.GenDecl).TokPos++ },
		func(g *ast.File) { g.Comments[0].List[0].Text = "// x" },
		func(g *ast.File) { g.Decls[0].(*ast.GenDecl).Specs[0].(*ast.ImportSpec).Comment = nil },
	} {
		vset := token.NewFileSet()
		a := goast.Convert(vset, "p.go", f)
		b := goast.Convert(vset, "p.go", f)
		mutate(b)
		c := cmp{gset: vset, vset: vset}
		c.value(reflect.ValueOf(a), reflect.ValueOf(b), "File")
		if c.diff == "" {
			t.Error("a mutated tree compared equal")
		}
	}
}

func TestScannerErrorInsideALazyBodyIsHeldToGoParser(t *testing.T) {
	var d Differ
	for _, body := range []string{"x := 'ab'", "x := 1\ny := 'ab'\n_ = x", "if true {\n\tx := 'ab'\n}", "x := \"unterminated\n_ = x"} {
		src := []byte("package p\n\nfunc F() {\n" + body + "\n}\n\nfunc G() {\n}\n")
		class, diff := d.CompareRecognize("f.go", src)
		if class != Declined {
			t.Errorf("%q: %s: %s", body, class, diff)
		}
	}
}

func FuzzParse(f *testing.F) {
	for _, src := range stdFiles(f, "go/parser/testdata", "go/ast", "go/types/testdata", "cmd/compile/internal/syntax/testdata") {
		f.Add(src)
	}
	f.Add([]byte(sample))
	var d Differ
	f.Fuzz(func(t *testing.T, src []byte) {
		if class, diff := d.Compare("f.go", src); !class.Explained() {
			t.Fatalf("%s: %s", class, diff)
		}
		if class, diff := d.CompareLazy("f.go", src); !class.Explained() {
			t.Fatalf("lazy: %s: %s", class, diff)
		}
		if class, diff := d.CompareOnDemand("f.go", src); !class.Explained() {
			t.Fatalf("on demand: %s: %s", class, diff)
		}
		if class, diff := d.CompareRecognize("f.go", src); !class.Explained() {
			t.Fatalf("recognize: %s: %s", class, diff)
		}
		if class, diff := d.CompareResolution("f.go", src); !class.Explained() {
			t.Fatalf("resolution: %s: %s", class, diff)
		}
	})
}

func TestCompareAllocatesNoPathStringsWhenTreesMatch(t *testing.T) {
	const depth = 1000
	src := []byte("package p\n\nvar x = " + strings.Repeat("(", depth) + "1" + strings.Repeat(")", depth) + "\n")
	var d Differ
	if class, diff := d.Compare("f.go", src); class != Equal {
		t.Fatalf("%s: %s", class, diff)
	}
	var before, after runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&before)
	d.Compare("f.go", src)
	runtime.ReadMemStats(&after)
	got := after.TotalAlloc - before.TotalAlloc
	if got > 1<<20 {
		t.Fatalf("Compare at depth %d allocated %d bytes", depth, got)
	}
}
