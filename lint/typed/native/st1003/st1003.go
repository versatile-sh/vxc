// Package st1003 is staticcheck's ST1003: identifiers that do not follow Go's naming conventions.
package st1003

import (
	"fmt"
	"go/ast"
	"go/token"
	"strings"
	"unicode"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/versatile-sh/vxc/lint/typed/native/config"
	"github.com/versatile-sh/vxc/lint/typed/native/internal/check"
)

// Analyzer reports, outside generated files, package names with underscores or capitals and declared names in
// ALL_CAPS, with underscores, or with initialisms (from the initialisms setting) in the wrong case.
var Analyzer = &analysis.Analyzer{
	Name:     "ST1003",
	Doc:      "Poorly chosen identifier",
	URL:      "https://staticcheck.dev/docs/checks/#ST1003",
	Requires: []*analysis.Analyzer{inspect.Analyzer, config.Analyzer},
	Run:      run,
}

func knownNameException(name string) bool {
	return name == "LastInsertId" || name == "kWh"
}

func allCaps(s string) bool {
	hasUppercaseLetters := false
	for _, r := range s {
		if !hasUppercaseLetters && r >= 'A' && r <= 'Z' {
			hasUppercaseLetters = true
		}
		if (r < 'A' || r > 'Z') && (r < '0' || r > '9') && r != '_' {
			return false
		}
	}
	return hasUppercaseLetters
}

type namer struct {
	r           *check.Reporter
	initialisms map[string]bool
}

func (n namer) check(id *ast.Ident, thing string) {
	if id.Name == "_" || knownNameException(id.Name) {
		return
	}
	if len(id.Name) >= 5 && allCaps(id.Name) && strings.Contains(id.Name, "_") {
		n.r.ReportHandwritten(id, "should not use ALL_CAPS in Go names; use CamelCase instead")
		return
	}
	should := lintName(id.Name, n.initialisms)
	if id.Name == should {
		return
	}
	if len(id.Name) > 2 && strings.Contains(id.Name[1:len(id.Name)-1], "_") {
		n.r.ReportHandwritten(id, fmt.Sprintf("should not use underscores in Go names; %s %s should be %s", thing, id.Name, should))
		return
	}
	n.r.ReportHandwritten(id, fmt.Sprintf("%s %s should be %s", thing, id.Name, should))
}

func (n namer) list(fl *ast.FieldList, thing string) {
	if fl == nil {
		return
	}
	for _, f := range fl.List {
		for _, id := range f.Names {
			n.check(id, thing)
		}
	}
}

func run(pass *analysis.Pass) (any, error) {
	il := config.For(pass).Initialisms
	n := namer{r: check.NewReporter(pass), initialisms: make(map[string]bool, len(il))}
	for _, word := range il {
		n.initialisms[word] = true
	}
	for _, f := range pass.Files {
		if !strings.HasSuffix(f.Name.Name, "_test") && strings.Contains(f.Name.Name, "_") {
			n.r.ReportHandwritten(f.Name, "should not use underscores in package names")
		}
		if strings.IndexFunc(f.Name.Name, unicode.IsUpper) != -1 {
			n.r.ReportHandwritten(f.Name, fmt.Sprintf("should not use MixedCaps in package name; %s should be %s", f.Name.Name, strings.ToLower(f.Name.Name)))
		}
	}
	needle := []ast.Node{
		(*ast.AssignStmt)(nil),
		(*ast.FuncDecl)(nil),
		(*ast.GenDecl)(nil),
		(*ast.InterfaceType)(nil),
		(*ast.RangeStmt)(nil),
		(*ast.StructType)(nil),
	}
	pass.ResultOf[inspect.Analyzer].(*inspector.Inspector).Preorder(needle, func(node ast.Node) {
		switch v := node.(type) {
		case *ast.AssignStmt:
			if v.Tok != token.DEFINE {
				return
			}
			for _, exp := range v.Lhs {
				if id, ok := exp.(*ast.Ident); ok {
					n.check(id, "var")
				}
			}
		case *ast.FuncDecl:
			if v.Body == nil {
				return
			}
			if check.InTest(pass, v.Pos()) &&
				(strings.HasPrefix(v.Name.Name, "Example") ||
					strings.HasPrefix(v.Name.Name, "Test") ||
					strings.HasPrefix(v.Name.Name, "Benchmark") ||
					strings.HasPrefix(v.Name.Name, "Fuzz")) {
				return
			}
			thing := "func"
			if v.Recv != nil {
				thing = "method"
			}
			if !isTechnicallyExported(v) {
				n.check(v.Name, thing)
			}
			n.list(v.Type.Params, thing+" parameter")
			n.list(v.Type.Results, thing+" result")
		case *ast.GenDecl:
			if v.Tok == token.IMPORT {
				return
			}
			var thing string
			switch v.Tok {
			case token.CONST:
				thing = "const"
			case token.TYPE:
				thing = "type"
			case token.VAR:
				thing = "var"
			}
			for _, spec := range v.Specs {
				switch s := spec.(type) {
				case *ast.TypeSpec:
					n.check(s.Name, thing)
				case *ast.ValueSpec:
					for _, id := range s.Names {
						n.check(id, thing)
					}
				}
			}
		case *ast.InterfaceType:
			for _, x := range v.Methods.List {
				ft, ok := x.Type.(*ast.FuncType)
				if !ok {
					continue
				}
				n.list(ft.Params, "interface method parameter")
				n.list(ft.Results, "interface method result")
			}
		case *ast.RangeStmt:
			if v.Tok == token.ASSIGN {
				return
			}
			if id, ok := v.Key.(*ast.Ident); ok {
				n.check(id, "range var")
			}
			if id, ok := v.Value.(*ast.Ident); ok {
				n.check(id, "range var")
			}
		case *ast.StructType:
			for _, f := range v.Fields.List {
				for _, id := range f.Names {
					n.check(id, "struct field")
				}
			}
		}
	})
	return nil, nil
}

func lintName(name string, initialisms map[string]bool) string {
	if name == "_" {
		return name
	}
	if strings.IndexFunc(name, func(r rune) bool { return !unicode.IsLower(r) }) == -1 {
		return name
	}
	runes := []rune(name)
	w, i := 0, 0
	for i+1 <= len(runes) {
		eow := false
		if i+1 == len(runes) {
			eow = true
		} else if runes[i+1] == '_' && i+1 != len(runes)-1 {
			eow = true
			n := 1
			for i+n+1 < len(runes) && runes[i+n+1] == '_' {
				n++
			}
			if i+n+1 < len(runes) && unicode.IsDigit(runes[i]) && unicode.IsDigit(runes[i+n+1]) {
				n--
			}
			copy(runes[i+1:], runes[i+n+1:])
			runes = runes[:len(runes)-n]
		} else if unicode.IsLower(runes[i]) && !unicode.IsLower(runes[i+1]) {
			eow = true
		}
		i++
		if !eow {
			continue
		}
		word := string(runes[w:i])
		if u := strings.ToUpper(word); initialisms[u] {
			if w == 0 && unicode.IsLower(runes[w]) {
				u = strings.ToLower(u)
			}
			copy(runes[w:], []rune(u))
		} else if w > 0 && strings.ToLower(word) == word {
			runes[w] = unicode.ToUpper(runes[w])
		}
		w = i
	}
	return string(runes)
}

func isTechnicallyExported(f *ast.FuncDecl) bool {
	if f.Recv != nil || f.Doc == nil {
		return false
	}
	const export = "//export "
	const linkname = "//go:linkname "
	for _, c := range f.Doc.List {
		if strings.HasPrefix(c.Text, export) && len(c.Text) == len(export)+len(f.Name.Name) && c.Text[len(export):] == f.Name.Name {
			return true
		}
		if strings.HasPrefix(c.Text, linkname) {
			return true
		}
	}
	return false
}
