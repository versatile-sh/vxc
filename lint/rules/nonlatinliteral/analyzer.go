// Package nonlatinliteral is vxc's gosmopolitan: literals with a rune of a watched Unicode script and uses of
// time.Local, as golangci-lint 2.15.0 reports them (see SPEC.md).
package nonlatinliteral

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"
	"unicode"
	"unicode/utf8"

	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/typedapi"
)

// Name is the linter name, the one golangci-lint reports under.
const Name = "gosmopolitan"

// Analyzer reports with golangci-lint's default settings: the Han script, no escape hatches, time.Local not allowed.
var Analyzer = New(typedapi.GosmopolitanSettings{WatchForScripts: []string{"Han"}})

// Configure builds the analyzer from a linters.settings.gosmopolitan entry.
func Configure(m map[string]any) (*analysis.Analyzer, error) {
	s, err := typedapi.DecodeGosmopolitan(m)
	if err != nil {
		return nil, err
	}
	return New(s), nil
}

type script struct {
	name  string
	table *unicode.RangeTable
}

type checker struct {
	pass        *analysis.Pass
	scripts     []script
	ascii       [utf8.RuneSelf]int8
	hatches     map[string]bool
	allowLocal  bool
	skipLiteral map[*ast.BasicLit]bool
}

// New returns the analyzer for the given settings; an empty WatchForScripts means Han.
func New(s typedapi.GosmopolitanSettings) *analysis.Analyzer {
	names := s.WatchForScripts
	if len(names) == 0 {
		names = []string{"Han"}
	}
	var scripts []script
	for _, n := range names {
		if t, ok := unicode.Scripts[n]; ok && !slices.ContainsFunc(scripts, func(c script) bool { return c.name == n }) {
			scripts = append(scripts, script{n, t})
		}
	}
	var hatches map[string]bool
	if len(s.EscapeHatches) > 0 {
		hatches = make(map[string]bool, len(s.EscapeHatches))
		for _, h := range s.EscapeHatches {
			hatches[h] = true
		}
	}
	proto := checker{scripts: scripts, hatches: hatches, allowLocal: s.AllowTimeLocal}
	for r := range proto.ascii {
		proto.ascii[r] = -1
		for i, sc := range scripts {
			if unicode.Is(sc.table, rune(r)) {
				proto.ascii[r] = int8(i)
				break
			}
		}
	}
	return &analysis.Analyzer{
		Name: Name,
		Doc:  "reports string literals with runes of watched writing systems and uses of time.Local",
		Run: func(pass *analysis.Pass) (any, error) {
			c := proto
			c.pass = pass
			for _, f := range pass.Files {
				c.skipLiteral = nil
				c.walk(f, true)
			}
			return nil, nil
		},
	}
}

func (c *checker) walk(root ast.Node, literals bool) {
	ast.Inspect(root, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.ImportSpec:
			return false
		case *ast.Field:
			if n.Tag != nil {
				if c.skipLiteral == nil {
					c.skipLiteral = map[*ast.BasicLit]bool{}
				}
				c.skipLiteral[n.Tag] = true
			}
		case *ast.BasicLit:
			if literals && n.Kind == token.STRING && !c.skipLiteral[n] {
				c.literal(n)
			}
		case *ast.Ident:
			if !c.allowLocal {
				c.local(n)
			}
		case *ast.CallExpr:
			if literals && c.hatches != nil && c.isHatch(n.Fun) {
				c.walk(n, false)
				return false
			}
		case *ast.CompositeLit:
			if literals && c.hatches != nil && n.Type != nil && c.isHatch(n.Type) {
				c.walk(n, false)
				return false
			}
		}
		return true
	})
}

func (c *checker) isHatch(e ast.Expr) bool {
	var id *ast.Ident
	switch e := e.(type) {
	case *ast.Ident:
		id = e
	case *ast.SelectorExpr:
		id = e.Sel
	default:
		return false
	}
	obj := c.pass.TypesInfo.Uses[id]
	if obj == nil || obj.Pkg() == nil {
		return false
	}
	switch o := obj.(type) {
	case *types.Func:
		if o.Type().(*types.Signature).Recv() != nil {
			return false
		}
	case *types.TypeName:
	default:
		return false
	}
	return c.hatches[obj.Pkg().Path()+"."+obj.Name()]
}

func (c *checker) local(id *ast.Ident) {
	if id.Name != "Local" {
		return
	}
	if obj := c.pass.TypesInfo.Uses[id]; obj != nil && obj.Pkg() != nil && obj.Pkg().Path() == "time" {
		c.pass.Report(analysis.Diagnostic{Pos: id.Pos(), Message: "usage of time.Local"})
	}
}

func (c *checker) literal(l *ast.BasicLit) {
	text := l.Value
	for i := 0; i < len(text); {
		if b := text[i]; b < utf8.RuneSelf {
			if k := c.ascii[b]; k >= 0 {
				c.report(l, i, c.scripts[k].name)
				return
			}
			i++
			continue
		}
		r, size := utf8.DecodeRuneInString(text[i:])
		for _, sc := range c.scripts {
			if unicode.Is(sc.table, r) {
				c.report(l, i, sc.name)
				return
			}
		}
		i += size
	}
}

func (c *checker) report(l *ast.BasicLit, offset int, name string) {
	c.pass.Report(analysis.Diagnostic{Pos: l.Pos() + token.Pos(offset), Message: "string literal contains rune in " + name + " script"})
}
