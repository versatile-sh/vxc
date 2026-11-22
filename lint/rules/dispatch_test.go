package rules_test

import (
	"fmt"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/kit/port"
	"github.com/versatile-sh/vxc/lint/golang/shallow"
	"github.com/versatile-sh/vxc/lint/rules"
)

const dotImports = `package x
import (
	. "fmt"
	. "context"
	"os"
	"time"
)
type T struct{ Println int }
func (T) Background() {}
func f(Print int) { Println(); _ = context.Background; _ = Background(); _ = os.Getenv; _ = time.Now() }
var _ = Sprint
func g() { os := 1; _ = os; time := T{}; _ = time.Println }
`

func sources(t *testing.T) map[string]string {
	t.Helper()
	out := map[string]string{"dot.go": dotImports}
	err := filepath.WalkDir("..", func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && strings.HasSuffix(p, ".go") && strings.Contains(filepath.ToSlash(p), "/testdata/") {
			b, rerr := os.ReadFile(p)
			if rerr == nil {
				out[p] = string(b)
			}
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func TestDispatchFindsWhatEachNodeRuleFindsAlone(t *testing.T) {
	var nodeRules []shallow.NodeRule
	for _, r := range rules.Default() {
		if nr, ok := r.(shallow.NodeRule); ok {
			nodeRules = append(nodeRules, nr)
		}
	}
	if len(nodeRules) == 0 {
		t.Fatal("no node rule")
	}
	total := 0
	var d shallow.Dispatch
	for name, src := range sources(t) {
		fset := token.NewFileSet()
		ast, err := parser.ParseFile(fset, name, src, parser.ParseComments|parser.SkipObjectResolution)
		if err != nil {
			continue
		}
		f := port.File{AST: ast, Src: []byte(src), Path: name, PkgPath: "m/pkg", Rel: "pkg", Module: "m"}
		tree := shallow.FromAST(f)
		for _, nr := range nodeRules {
			var alone, together []string
			rec := func(into *[]string) port.Report {
				return func(pos token.Pos, format string, args ...any) {
					*into = append(*into, fmt.Sprintf("%d %s", pos, fmt.Sprintf(format, args...)))
				}
			}
			nr.CheckStore(tree, rec(&alone))
			visit, ok := nr.Plan(tree, rec(&together))
			if !ok {
				t.Fatalf("%s: %s needs bodies of a full tree", name, nr.Name())
			}
			if visit != nil {
				d.Add(nr.Kinds(), visit)
			}
			d.Run(tree.Store)
			slices.Sort(alone)
			slices.Sort(together)
			if !slices.Equal(alone, together) {
				t.Errorf("%s: %s alone %q, dispatched %q", name, nr.Name(), alone, together)
			}
			total += len(alone)
		}
	}
	if total == 0 {
		t.Fatal("no finding to compare")
	}
}

func TestSeenKindsCoverTheKindsOfTheNodes(t *testing.T) {
	for name, src := range sources(t) {
		ast, err := parser.ParseFile(token.NewFileSet(), name, src, parser.ParseComments|parser.SkipObjectResolution)
		if err != nil {
			continue
		}
		s := shallow.FromAST(port.File{AST: ast, Src: []byte(src), Path: name}).Store
		for _, k := range s.Kind[1:] {
			if !shallow.Kinds(k).Intersects(s.Seen) {
				t.Fatalf("%s: kind %d is not in Seen", name, k)
			}
		}
	}
}
