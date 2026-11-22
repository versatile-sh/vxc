// Package version is vxc_parser's version pass: it reports the language features a file uses before the Go version it is
// built for, with go/types' messages and positions, for the gates that need no type information.
package version

import (
	"go/version"

	"github.com/versatile-sh/vxc/parser/ast"
	"github.com/versatile-sh/vxc/parser/scan"
)

// Gate is one language feature and the Go version that introduced it.
type Gate struct {
	Feature string
	Since   string
}

// The gates this pass checks, as go/types words them.
var (
	TypeAlias        = Gate{"type alias", "go1.9"}
	GenericTypeAlias = Gate{"generic type alias", "go1.23"}
	TypeParameter    = Gate{"type parameter", "go1.18"}
	GenericMethod    = Gate{"generic method", "go1.27"}
	Underscore       = Gate{"underscore in numeric literal", "go1.13"}
	BinaryLiteral    = Gate{"binary literal", "go1.13"}
	OctalLiteral     = Gate{"0o/0O-style octal literal", "go1.13"}
	HexFloat         = Gate{"hexadecimal floating-point literal", "go1.13"}
)

// Syntactic lists the gates Check reports.
var Syntactic = []Gate{TypeAlias, GenericTypeAlias, TypeParameter, GenericMethod, Underscore, BinaryLiteral, OctalLiteral, HexFloat}

// Diagnostic is one version error: the offset go/types reports it at and its message.
type Diagnostic struct {
	Offset int
	Msg    string
}

// Lang returns the language version go/types uses for the file: max(its //go:build version, go1.21) when it has one,
// else module, the go directive of its module ("" checks nothing).
func Lang(f *ast.File, module string) string {
	if v := version.Lang(f.GoVersion); v != "" {
		return version.Lang(maxVersion(v, "go1.21"))
	}
	return version.Lang(module)
}

func maxVersion(a, b string) string {
	if version.Compare(a, b) >= 0 {
		return a
	}
	return b
}

// Check returns the version errors of the parsed parts of f under the module's go directive, in source order of nodes
// and then literals.
func Check(f *ast.File, module string) []Diagnostic {
	lang := Lang(f, module)
	if lang == "" {
		return nil
	}
	var pkg string
	if r := f.Root(1); r.Name() != 0 {
		pkg = string(f.Name(f.Ident(r.Name()).NameID()))
	}
	var out []Diagnostic
	report := func(off uint32, g Gate) bool {
		if version.Compare(lang, g.Since) >= 0 {
			return true
		}
		out = append(out, Diagnostic{Offset: int(off), Msg: g.Feature + " requires " + g.Since + " or later"})
		return false
	}
	for id, k := range f.Kind {
		switch k {
		case ast.KindTypeSpec:
			s := f.TypeSpec(ast.NodeID(id))
			tparam0 := firstTypeParam(f, s.TypeParams())
			if s.Assign() != ast.NoTok {
				if tparam0 >= 0 && !report(uint32(tparam0), GenericTypeAlias) {
					continue
				}
				report(f.TokOff[s.Assign()], TypeAlias)
				continue
			}
			if tparam0 >= 0 {
				report(uint32(tparam0), TypeParameter)
			}
		case ast.KindFuncDecl:
			d := f.FuncDecl(ast.NodeID(id))
			tparam0 := firstTypeParam(f, f.FuncType(d.Type()).TypeParams())
			if tparam0 < 0 {
				continue
			}
			name := string(f.Name(f.Ident(d.Name()).NameID()))
			switch {
			case d.Recv() != 0 && len(f.FieldList(d.Recv()).List()) > 0:
				report(uint32(tparam0), GenericMethod)
			case name != "init" && (name != "main" || pkg != "main"):
				report(uint32(tparam0), TypeParameter)
			}
		}
	}
	if version.Compare(lang, "go1.13") < 0 {
		for t, k := range f.TokKind {
			if k == scan.Int || k == scan.Float || k == scan.Imag {
				if g, ok := literal(f.TokText(uint32(t)), k); ok {
					report(f.TokOff[t], g)
				}
			}
		}
	}
	return out
}

func firstTypeParam(f *ast.File, list ast.NodeID) int {
	if list == 0 {
		return -1
	}
	fields := f.FieldList(list).List()
	if len(fields) == 0 {
		return -1
	}
	fd := f.Field(fields[0])
	if names := fd.Names(); len(names) > 0 {
		return int(f.IdentOffset(names[0]))
	}
	return -1
}

func literal(s []byte, k scan.Kind) (Gate, bool) {
	if len(s) <= 2 {
		return Gate{}, false
	}
	for _, c := range s {
		if c == '_' {
			return Underscore, true
		}
	}
	if s[0] != '0' {
		return Gate{}, false
	}
	switch s[1] {
	case 'b', 'B':
		return BinaryLiteral, true
	case 'o', 'O':
		return OctalLiteral, true
	case 'x', 'X':
		if k != scan.Int {
			return HexFloat, true
		}
	}
	return Gate{}, false
}
