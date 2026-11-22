package conformance

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/scanner"
	"go/token"
	"strings"

	"github.com/versatile-sh/vxc/parser/goast"
	"github.com/versatile-sh/vxc/parser/syntax"
)

// VxcParser is the vxc_parser side, in process: each Go file of the scenario parsed by parser/syntax and converted
// to go/ast by parser/goast with lazy bodies; errors come from a parse of every body; the tree is printed with ast.Fprint and resolved positions, an error as its position.
func VxcParser() Side {
	return Side{
		Name:    "vxc_parser",
		Version: func(context.Context) (string, error) { return "vxc_parser (this checkout)", nil },
		Run: func(_ context.Context, _ string, s *Scenario) (Observation, error) {
			o := Observation{Class: Clean}
			for _, name := range goFiles(s) {
				src := input(s, name)
				p := syntax.Parser{Bodies: syntax.All}
				_, err := p.Parse(src)
				var perrs syntax.ParseErrors
				switch {
				case errors.As(err, &perrs) && len(perrs) > 0:
					o.Class = Errored
					o.Reason += err.Error() + "\n"
					o.Lines = append(o.Lines, "error: "+position(name, src, perrs[0].Offset)+": "+perrs[0].Msg)
				case err != nil:
					return o, err
				default:
					var lazy syntax.Parser
					lf, _ := lazy.Parse(src)
					fset := token.NewFileSet()
					o.Lines = append(o.Lines, dump(name, fset, goast.Convert(fset, name, lf))...)
				}
			}
			return o, nil
		},
	}
}

// GoParser is the go/parser side: ParseComments and SkipObjectResolution, the mode vxc_parser matches, with every
// function body emptied, since vxc_parser reads bodies lazily; an error is the first one go/parser lists.
func GoParser() Side {
	return Side{
		Name: "go/parser",
		Version: func(ctx context.Context) (string, error) {
			v, err := pins.Verify(ctx, "go")
			return "go/parser " + v, err
		},
		Run: func(_ context.Context, _ string, s *Scenario) (Observation, error) {
			o := Observation{Class: Clean}
			for _, name := range goFiles(s) {
				src := input(s, name)
				fset := token.NewFileSet()
				f, err := parser.ParseFile(fset, name, src, parser.ParseComments|parser.SkipObjectResolution)
				var list scanner.ErrorList
				switch {
				case errors.As(err, &list) && len(list) > 0:
					o.Class = Errored
					o.Reason += err.Error() + "\n"
					o.Lines = append(o.Lines, "error: "+position(name, src, list[0].Pos.Offset)+": "+list[0].Msg)
				case err != nil:
					return o, err
				default:
					ast.Inspect(f, func(n ast.Node) bool {
						switch n := n.(type) {
						case *ast.FuncDecl:
							if n.Body != nil {
								n.Body.List = nil
							}
						case *ast.FuncLit:
							n.Body.List = nil
						}
						return true
					})
					o.Lines = append(o.Lines, dump(name, fset, f)...)
				}
			}
			return o, nil
		},
	}
}

func position(name string, src []byte, offset int) string {
	offset = min(max(offset, 0), len(src))
	before := src[:offset]
	line := bytes.Count(before, []byte("\n")) + 1
	col := offset - bytes.LastIndexByte(before, '\n')
	return fmt.Sprintf("%s:%d:%d", name, line, col)
}

func dump(name string, fset *token.FileSet, f *ast.File) []string {
	var b strings.Builder
	if err := ast.Fprint(&b, fset, f, ast.NotNilFilter); err != nil {
		return []string{"error: " + name + ": " + err.Error()}
	}
	var out []string
	for _, l := range strings.Split(strings.TrimRight(b.String(), "\n"), "\n") {
		out = append(out, name+" "+l)
	}
	return out
}
