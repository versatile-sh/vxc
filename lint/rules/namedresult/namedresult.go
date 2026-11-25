// Package namedresult is the nonamedreturns linter of golangci-lint as a per-file syntax rule: named results of functions, methods and function literals.
package namedresult

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/versatile-sh/vxc/kit/port"
	"github.com/versatile-sh/vxc/lint/golang/shallow"
	vx "github.com/versatile-sh/vxc/parser/ast"
)

// Name is the rule name used in findings and in rule selection.
const Name = "named-result"

// Options changes what the rule reports; both are off by default, as in golangci-lint's nonamedreturns: ReportErrorInDefer drops the
// error-in-defer exemption and AllowUnusedNamedReturns reports only a result the body references or a naked return fills.
type Options struct {
	ReportErrorInDefer      bool `yaml:"report-error-in-defer,omitempty"`
	AllowUnusedNamedReturns bool `yaml:"allow-unused-named-returns,omitempty"`
}

// Rule reports every named, non-blank result of a function, method or function literal with a body, unless an option exempts it.
type Rule struct{ o Options }

// Configure returns a copy of the rule with the options applied.
func (r Rule) Configure(o Options) Rule {
	r.o = o
	return r
}

// Name returns the rule name.
func (Rule) Name() string { return Name }

// SilentOnGenerated reports that Check finds nothing in a generated file.
func (Rule) SilentOnGenerated() bool { return true }

// Bodies says the rule reads every function body.
func (Rule) Bodies(port.File) port.Need { return port.Need{All: true} }

// CheckStore runs the rule once the bodies are parsed (false asks the engine for them). A file with no named result costs
// a scan of the store; any other is checked on its go/ast tree, parsed here when the engine kept none.
func (r Rule) CheckStore(t shallow.Tree, report port.Report) bool {
	if !t.Full {
		return false
	}
	if !hasNamedResults(t) {
		return true
	}
	if t.AST != nil {
		r.Check(t.File, report)
		return true
	}
	fset := token.NewFileSet()
	f, _ := parser.ParseFile(fset, t.Path, t.Src, parser.ParseComments|parser.SkipObjectResolution)
	if f == nil {
		return true
	}
	file := fset.File(f.Pos())
	t.AST = f
	r.Check(t.File, func(pos token.Pos, format string, args ...any) {
		report(t.Base+token.Pos(file.Offset(pos)), format, args...)
	})
	return true
}

func hasNamedResults(t shallow.Tree) bool {
	s := t.Store
	for id, k := range s.Kind {
		if k != vx.KindFuncType {
			continue
		}
		res := s.FuncType(vx.NodeID(id)).Results()
		if res == 0 {
			continue
		}
		for _, fl := range s.FieldList(res).List() {
			for _, n := range s.Field(fl).Names() {
				if name, _ := t.Ident(n); string(name) != "_" {
					return true
				}
			}
		}
	}
	return false
}

// Check runs the rule on one file; generated files are skipped, as golangci-lint's generated "strict" exclusion does.
func (r Rule) Check(f port.File, report port.Report) {
	if ast.IsGenerated(f.AST) {
		return
	}
	var env *fileEnv
	ast.Inspect(f.AST, func(n ast.Node) bool {
		var typ *ast.FuncType
		var body *ast.BlockStmt
		switch fn := n.(type) {
		case *ast.FuncDecl:
			typ, body = fn.Type, fn.Body
		case *ast.FuncLit:
			typ, body = fn.Type, fn.Body
		default:
			return true
		}
		if body == nil || !hasNamedResult(typ) {
			return true
		}
		if env == nil {
			env = newEnv(f.AST)
		}
		r.check(env, n, typ, body, report)
		return true
	})
}

func hasNamedResult(t *ast.FuncType) bool {
	if t.Results == nil {
		return false
	}
	for _, f := range t.Results.List {
		for _, n := range f.Names {
			if n.Name != "_" {
				return true
			}
		}
	}
	return false
}

type result struct {
	ident    *ast.Ident
	typ      ast.Expr
	used     bool
	assigned bool
	deferred bool
}

type walker struct {
	scopes   []map[string]*result
	depth    int
	deferLit int
	naked    bool
	valued   bool
}

func (r Rule) check(env *fileEnv, n ast.Node, typ *ast.FuncType, body *ast.BlockStmt, report port.Report) {
	w := &walker{}
	w.push()
	var all []*result
	if d, ok := n.(*ast.FuncDecl); ok && d.Recv != nil {
		w.declareFields(d.Recv)
	}
	w.declareFields(typ.Params)
	for _, f := range typ.Results.List {
		for _, id := range f.Names {
			if id.Name == "_" {
				continue
			}
			res := &result{ident: id, typ: f.Type}
			w.scopes[0][id.Name] = res
			all = append(all, res)
		}
	}
	w.stmts(body.List)
	for _, res := range all {
		if !r.reports(env, w, res) {
			continue
		}
		suffix := "found"
		if r.o.AllowUnusedNamedReturns {
			suffix = "must not be referenced or used by a naked return"
		}
		report(res.ident.Pos(), `named return "%s" with type "%s" %s`, res.ident.Name, env.typeString(res.typ), suffix)
	}
}

func (r Rule) reports(env *fileEnv, w *walker, res *result) bool {
	if r.o.AllowUnusedNamedReturns {
		return res.used || w.naked
	}
	if r.o.ReportErrorInDefer {
		return true
	}
	return !env.isError(res.typ) || !res.deferred || (!res.assigned && !w.valued)
}

func (w *walker) push() { w.scopes = append(w.scopes, map[string]*result{}) }
func (w *walker) pop()  { w.scopes = w.scopes[:len(w.scopes)-1] }

func (w *walker) declare(id *ast.Ident) {
	if id != nil && id.Name != "_" {
		w.scopes[len(w.scopes)-1][id.Name] = nil
	}
}

func (w *walker) declareFields(l *ast.FieldList) {
	if l == nil {
		return
	}
	for _, f := range l.List {
		for _, id := range f.Names {
			w.declare(id)
		}
	}
}

func (w *walker) lookup(name string) (*result, bool) {
	for i := len(w.scopes) - 1; i >= 0; i-- {
		if res, ok := w.scopes[i][name]; ok {
			return res, true
		}
	}
	return nil, false
}

func (w *walker) ref(id *ast.Ident, assign bool) {
	res, _ := w.lookup(id.Name)
	if res == nil {
		return
	}
	res.used = true
	if assign {
		res.assigned = true
	}
	if w.deferLit > 0 {
		res.deferred = true
	}
}

func (w *walker) stmts(l []ast.Stmt) {
	for _, s := range l {
		w.node(s)
	}
}

func (w *walker) exprs(l []ast.Expr) {
	for _, e := range l {
		w.node(e)
	}
}

func (w *walker) assignTarget(e ast.Expr) {
	switch x := e.(type) {
	case *ast.Ident:
		w.ref(x, true)
	case *ast.ParenExpr:
		w.assignTarget(x.X)
	default:
		w.node(e)
	}
}

func (w *walker) node(n ast.Node) {
	switch x := n.(type) {
	case nil:
	case *ast.Ident:
		w.ref(x, false)
	case *ast.FuncLit:
		w.push()
		w.declareFields(x.Type.Params)
		w.declareFields(x.Type.Results)
		w.depth++
		w.stmts(x.Body.List)
		w.depth--
		w.pop()
	case *ast.FuncType, *ast.StructType, *ast.InterfaceType, *ast.BasicLit, *ast.BranchStmt, *ast.EmptyStmt:
	case *ast.SelectorExpr:
		w.node(x.X)
	case *ast.CompositeLit:
		w.node(x.Type)
		key := false
		switch x.Type.(type) {
		case *ast.MapType, *ast.ArrayType:
			key = true
		}
		for _, e := range x.Elts {
			if kv, ok := e.(*ast.KeyValueExpr); ok {
				if key {
					w.node(kv.Key)
				}
				w.node(kv.Value)
				continue
			}
			w.node(e)
		}
	case *ast.BlockStmt:
		w.push()
		w.stmts(x.List)
		w.pop()
	case *ast.LabeledStmt:
		w.node(x.Stmt)
	case *ast.AssignStmt:
		w.exprs(x.Rhs)
		for _, l := range x.Lhs {
			id, ok := l.(*ast.Ident)
			switch {
			case x.Tok == token.DEFINE && ok:
				if _, here := w.scopes[len(w.scopes)-1][id.Name]; here {
					w.ref(id, true)
				} else {
					w.declare(id)
				}
			default:
				w.assignTarget(l)
			}
		}
	case *ast.IncDecStmt:
		w.assignTarget(x.X)
	case *ast.DeclStmt:
		gd, ok := x.Decl.(*ast.GenDecl)
		if !ok {
			return
		}
		for _, s := range gd.Specs {
			switch sp := s.(type) {
			case *ast.ValueSpec:
				w.exprs(sp.Values)
				for _, id := range sp.Names {
					w.declare(id)
				}
			case *ast.TypeSpec:
				w.declare(sp.Name)
			}
		}
	case *ast.ReturnStmt:
		if w.depth == 0 {
			if len(x.Results) == 0 {
				w.naked = true
			} else {
				w.valued = true
			}
		}
		w.exprs(x.Results)
	case *ast.DeferStmt:
		w.exprs(x.Call.Args)
		if lit, ok := x.Call.Fun.(*ast.FuncLit); ok {
			w.deferLit++
			w.node(lit)
			w.deferLit--
			return
		}
		w.node(x.Call.Fun)
	case *ast.IfStmt:
		w.push()
		w.node(x.Init)
		w.node(x.Cond)
		w.node(x.Body)
		w.node(x.Else)
		w.pop()
	case *ast.ForStmt:
		w.push()
		w.node(x.Init)
		w.node(x.Cond)
		w.node(x.Post)
		w.node(x.Body)
		w.pop()
	case *ast.RangeStmt:
		w.node(x.X)
		w.push()
		if x.Tok == token.DEFINE {
			for _, e := range []ast.Expr{x.Key, x.Value} {
				if id, ok := e.(*ast.Ident); ok {
					w.declare(id)
				}
			}
		} else {
			if x.Key != nil {
				w.assignTarget(x.Key)
			}
			if x.Value != nil {
				w.assignTarget(x.Value)
			}
		}
		w.node(x.Body)
		w.pop()
	case *ast.SwitchStmt:
		w.push()
		w.node(x.Init)
		w.node(x.Tag)
		w.clauses(x.Body)
		w.pop()
	case *ast.TypeSwitchStmt:
		w.push()
		w.node(x.Init)
		var bound *ast.Ident
		switch a := x.Assign.(type) {
		case *ast.AssignStmt:
			w.exprs(a.Rhs)
			if len(a.Lhs) == 1 {
				bound, _ = a.Lhs[0].(*ast.Ident)
			}
		case *ast.ExprStmt:
			w.node(a.X)
		}
		for _, c := range x.Body.List {
			cc := c.(*ast.CaseClause)
			w.exprs(cc.List)
			w.push()
			w.declare(bound)
			w.stmts(cc.Body)
			w.pop()
		}
		w.pop()
	case *ast.SelectStmt:
		w.clauses(x.Body)
	default:
		ast.Inspect(n, func(c ast.Node) bool {
			if c == n {
				return true
			}
			w.node(c)
			return false
		})
	}
}

func (w *walker) clauses(b *ast.BlockStmt) {
	for _, c := range b.List {
		w.push()
		switch cc := c.(type) {
		case *ast.CaseClause:
			w.exprs(cc.List)
			w.stmts(cc.Body)
		case *ast.CommClause:
			w.node(cc.Comm)
			w.stmts(cc.Body)
		}
		w.pop()
	}
}

type fileEnv struct {
	aliases map[string]ast.Expr
	shadow  map[string]bool
	imports map[string]string
}

var versionElem = regexp.MustCompile(`^v[0-9]+$`)

func newEnv(f *ast.File) *fileEnv {
	e := &fileEnv{aliases: map[string]ast.Expr{}, shadow: map[string]bool{}, imports: map[string]string{}}
	for _, d := range f.Decls {
		gd, ok := d.(*ast.GenDecl)
		if !ok {
			continue
		}
		for _, s := range gd.Specs {
			switch sp := s.(type) {
			case *ast.TypeSpec:
				if sp.Assign.IsValid() {
					e.aliases[sp.Name.Name] = sp.Type
				} else {
					e.shadow[sp.Name.Name] = true
				}
			case *ast.ImportSpec:
				if sp.Name == nil || sp.Name.Name == "_" || sp.Name.Name == "." {
					continue
				}
				p, err := strconv.Unquote(sp.Path.Value)
				if err != nil {
					continue
				}
				e.imports[sp.Name.Name] = packageName(p)
			}
		}
	}
	return e
}

func packageName(p string) string {
	base := path.Base(p)
	if versionElem.MatchString(base) && strings.Contains(p, "/") {
		base = path.Base(path.Dir(p))
	}
	if i := strings.IndexByte(base, '.'); i > 0 {
		base = base[:i]
	}
	return base
}

func (e *fileEnv) isError(t ast.Expr) bool {
	for range 8 {
		switch x := t.(type) {
		case *ast.ParenExpr:
			t = x.X
			continue
		case *ast.Ident:
			if x.Name == "error" {
				return !e.shadow["error"]
			}
			next, ok := e.aliases[x.Name]
			if !ok {
				return false
			}
			t = next
			continue
		}
		return false
	}
	return false
}

func (e *fileEnv) typeString(t ast.Expr) string {
	var b strings.Builder
	e.write(&b, t)
	return b.String()
}

func (e *fileEnv) write(b *strings.Builder, t ast.Expr) {
	switch x := t.(type) {
	case *ast.Ident:
		b.WriteString(x.Name)
	case *ast.ParenExpr:
		e.write(b, x.X)
	case *ast.SelectorExpr:
		if id, ok := x.X.(*ast.Ident); ok {
			if name, renamed := e.imports[id.Name]; renamed {
				b.WriteString(name)
			} else {
				b.WriteString(id.Name)
			}
		} else {
			e.write(b, x.X)
		}
		b.WriteByte('.')
		b.WriteString(x.Sel.Name)
	case *ast.StarExpr:
		b.WriteByte('*')
		e.write(b, x.X)
	case *ast.ArrayType:
		b.WriteByte('[')
		if x.Len != nil {
			e.write(b, x.Len)
		}
		b.WriteByte(']')
		e.write(b, x.Elt)
	case *ast.Ellipsis:
		b.WriteString("...")
		if x.Elt != nil {
			e.write(b, x.Elt)
		}
	case *ast.MapType:
		b.WriteString("map[")
		e.write(b, x.Key)
		b.WriteByte(']')
		e.write(b, x.Value)
	case *ast.ChanType:
		switch x.Dir {
		case ast.RECV:
			b.WriteString("<-chan ")
		case ast.SEND:
			b.WriteString("chan<- ")
		default:
			b.WriteString("chan ")
			if el, ok := x.Value.(*ast.ChanType); ok && el.Dir == ast.RECV {
				b.WriteByte('(')
				e.write(b, el)
				b.WriteByte(')')
				return
			}
		}
		e.write(b, x.Value)
	case *ast.FuncType:
		b.WriteString("func")
		e.signature(b, x)
	case *ast.StructType:
		b.WriteString("struct{")
		first := true
		for _, f := range x.Fields.List {
			names := len(f.Names)
			if names == 0 {
				names = 1
			}
			for i := 0; i < names; i++ {
				if !first {
					b.WriteString("; ")
				}
				first = false
				if len(f.Names) > 0 {
					b.WriteString(f.Names[i].Name)
					b.WriteByte(' ')
				}
				e.write(b, f.Type)
				if f.Tag != nil {
					b.WriteByte(' ')
					if s, err := strconv.Unquote(f.Tag.Value); err == nil {
						b.WriteString(strconv.Quote(s))
					} else {
						b.WriteString(f.Tag.Value)
					}
				}
			}
		}
		b.WriteByte('}')
	case *ast.InterfaceType:
		e.iface(b, x)
	case *ast.IndexExpr:
		e.write(b, x.X)
		b.WriteByte('[')
		e.write(b, x.Index)
		b.WriteByte(']')
	case *ast.IndexListExpr:
		e.write(b, x.X)
		b.WriteByte('[')
		for i, a := range x.Indices {
			if i > 0 {
				b.WriteString(", ")
			}
			e.write(b, a)
		}
		b.WriteByte(']')
	case *ast.BasicLit:
		b.WriteString(x.Value)
	case *ast.UnaryExpr:
		b.WriteString(x.Op.String())
		e.write(b, x.X)
	case *ast.BinaryExpr:
		e.write(b, x.X)
		b.WriteString(" " + x.Op.String() + " ")
		e.write(b, x.Y)
	}
}

func (e *fileEnv) signature(b *strings.Builder, f *ast.FuncType) {
	b.WriteByte('(')
	e.fields(b, f.Params)
	b.WriteByte(')')
	if f.Results == nil || len(f.Results.List) == 0 {
		return
	}
	if len(f.Results.List) == 1 && len(f.Results.List[0].Names) == 0 {
		b.WriteByte(' ')
		e.write(b, f.Results.List[0].Type)
		return
	}
	b.WriteString(" (")
	e.fields(b, f.Results)
	b.WriteByte(')')
}

func (e *fileEnv) fields(b *strings.Builder, l *ast.FieldList) {
	if l == nil {
		return
	}
	first := true
	for _, f := range l.List {
		names := len(f.Names)
		if names == 0 {
			names = 1
		}
		for i := 0; i < names; i++ {
			if !first {
				b.WriteString(", ")
			}
			first = false
			if len(f.Names) > 0 {
				b.WriteString(f.Names[i].Name)
				b.WriteByte(' ')
			}
			e.write(b, f.Type)
		}
	}
}

func (e *fileEnv) iface(b *strings.Builder, x *ast.InterfaceType) {
	type method struct {
		name string
		typ  *ast.FuncType
	}
	var methods []method
	var embedded []ast.Expr
	for _, f := range x.Methods.List {
		if ft, ok := f.Type.(*ast.FuncType); ok && len(f.Names) == 1 {
			methods = append(methods, method{f.Names[0].Name, ft})
			continue
		}
		embedded = append(embedded, f.Type)
	}
	sort.SliceStable(methods, func(i, j int) bool { return methods[i].name < methods[j].name })
	b.WriteString("interface{")
	n := 0
	for _, m := range methods {
		if n > 0 {
			b.WriteString("; ")
		}
		n++
		b.WriteString(m.name)
		e.signature(b, m.typ)
	}
	for _, t := range embedded {
		if n > 0 {
			b.WriteString("; ")
		}
		n++
		e.write(b, t)
	}
	b.WriteByte('}')
}
