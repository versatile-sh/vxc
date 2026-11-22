package differ

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"reflect"
	"sort"

	vx "github.com/versatile-sh/vxc/parser/ast"
	"github.com/versatile-sh/vxc/parser/goast"
	"github.com/versatile-sh/vxc/parser/semantic"
	"github.com/versatile-sh/vxc/parser/syntax"
)

// CompareResolution resolves src fully parsed with package semantic and compares each identifier's object (kind, name,
// declaration, data) and the unresolved identifiers with go/parser's object resolution.
func (d *Differ) CompareResolution(filename string, src []byte) (Class, string) {
	fset := token.NewFileSet()
	want, err := parser.ParseFile(fset, filename, src, parser.ParseComments)
	d.p.Bodies = syntax.All
	f, verr := d.p.Parse(src)
	if f == nil {
		return OnlyVxc, verr.Error()
	}
	var info semantic.Info
	var r semantic.Resolver
	r.Resolve(f, &info)
	if err != nil && (want.Scope == nil || f.Aborted || info.TooDeep) {
		return BothReject, ""
	}
	base := fset.File(want.Package).Base()
	a := goIdents(want, base)
	b := vxIdents(f, &info)
	if diff := diffLists(a, b); diff != "" {
		return ResolveDiff, diff
	}
	var ua, ub []string
	for _, id := range want.Unresolved {
		ua = append(ua, fmt.Sprintf("%d %s", int(id.Pos())-base, id.Name))
	}
	for _, id := range info.Unresolved {
		ub = append(ub, fmt.Sprintf("%d %s", f.IdentOffset(id), f.Name(f.Ident(id).NameID())))
	}
	sort.Strings(ua)
	sort.Strings(ub)
	if !reflect.DeepEqual(ua, ub) {
		return ResolveDiff, fmt.Sprintf("unresolved: go/parser %v, vxc %v", ua, ub)
	}
	if err != nil {
		return Rejected, ""
	}
	return Equal, ""
}

func diffLists(a, b []string) string {
	for i := range min(len(a), len(b)) {
		if a[i] != b[i] {
			return fmt.Sprintf("identifier %d: go/parser %s, vxc %s", i, a[i], b[i])
		}
	}
	if len(a) != len(b) {
		return fmt.Sprintf("go/parser has %d identifiers, vxc %d", len(a), len(b))
	}
	return ""
}

func goIdents(file *ast.File, base int) []string {
	ids := map[*ast.Object]int{}
	var out []string
	ast.Inspect(file, func(n ast.Node) bool {
		id, ok := n.(*ast.Ident)
		if !ok {
			return true
		}
		ref := "nil"
		if o := id.Obj; o != nil {
			k, seen := ids[o]
			if !seen {
				k = len(ids)
				ids[o] = k
			}
			data := "-"
			if i, ok := o.Data.(int); ok {
				data = fmt.Sprint(i)
			}
			decl := "nil"
			if p, ok := o.Decl.(ast.Node); ok {
				decl = fmt.Sprintf("%T@%d", o.Decl, int(p.Pos())-base)
			}
			ref = fmt.Sprintf("#%d %s %s %s %s", k, o.Kind, o.Name, decl, data)
		}
		out = append(out, fmt.Sprintf("%d %s -> %s", int(id.Pos())-base, id.Name, ref))
		return true
	})
	return out
}

func vxIdents(f *vx.File, info *semantic.Info) []string {
	ids := map[int32]int{}
	var out []string
	f.Walk(1, func(id vx.NodeID) bool {
		if f.Kind[id] != vx.KindIdent {
			return true
		}
		ref := "nil"
		if o := info.Obj[id]; o > 0 {
			sym := o - 1
			k, seen := ids[sym]
			if !seen {
				k = len(ids)
				ids[sym] = k
			}
			data := "-"
			if info.Data[sym] >= 0 {
				data = fmt.Sprint(info.Data[sym])
			}
			ref = fmt.Sprintf("#%d %s %s %s %s", k, info.Kind[sym], f.Name(info.Name[sym]), declOf(f, info.Decl[sym]), data)
		}
		out = append(out, fmt.Sprintf("%d %s -> %s", f.IdentOffset(id), f.Name(f.Ident(id).NameID()), ref))
		return true
	}, nil)
	return out
}

func declOf(f *vx.File, decl vx.NodeID) string {
	if f.Kind[decl] == vx.KindRangeStmt {
		key := f.RangeStmt(decl).Key()
		pos, _ := goast.Span(f, key)
		return fmt.Sprintf("*ast.AssignStmt@%d", pos)
	}
	pos, _ := goast.Span(f, decl)
	return fmt.Sprintf("*ast.%s@%d", f.Kind[decl], pos)
}
