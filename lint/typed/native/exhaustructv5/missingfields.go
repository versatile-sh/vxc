package exhaustructv5

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"go/version"
	"slices"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/versatile-sh/vxc/lint/typed/native/exhaustructv5/internal/directive"
	"github.com/versatile-sh/vxc/lint/typed/native/exhaustructv5/internal/structure"
	"github.com/versatile-sh/vxc/lint/typedapi"
)

type missingFieldsVisitor struct {
	pass      *analysis.Pass
	config    *typedapi.ExhaustructV5Settings
	processor *structure.Processor
}

func newMissingFieldsVisitor(
	pass *analysis.Pass,
	config *typedapi.ExhaustructV5Settings,
	processor *structure.Processor,
) *missingFieldsVisitor {
	return &missingFieldsVisitor{
		pass:      pass,
		config:    config,
		processor: processor,
	}
}

func (v *missingFieldsVisitor) run() {
	insp := v.pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)

	insp.WithStack([]ast.Node{(*ast.CompositeLit)(nil)}, v.visit)
}

func (v *missingFieldsVisitor) visit(n ast.Node, push bool, stack []ast.Node) bool {
	if !push {
		return true
	}

	lit, ok := n.(*ast.CompositeLit)
	if !ok {
		return true
	}

	lv := literalVisitor{missingFieldsVisitor: v, lit: lit, stack: stack}
	lv.process()

	return true
}

type literalVisitor struct {
	*missingFieldsVisitor

	lit   *ast.CompositeLit
	stack []ast.Node
}

type literal struct {
	strct    *structure.Struct
	ignored  bool
	enforced bool
}

func (l literal) shouldCheck(explicitMode bool) bool {
	if l.ignored {
		return false
	}

	if l.enforced {
		return true
	}

	if l.strct.IsIgnored() {
		return false
	}

	if l.strct.IsEnforced() {
		return true
	}

	return !explicitMode
}

func (lv literalVisitor) process() {
	lit, ok := lv.resolveLiteral()
	if !ok {
		return
	}

	if len(lv.lit.Elts) == 0 && lv.checkEmptyAllowed(lit.strct) {
		return
	}

	if pos, msg := lv.checkLiteral(lit); pos != nil {
		lv.pass.Reportf(*pos, "%s", msg)
	}
}

func (lv literalVisitor) resolveLiteral() (lit literal, ok bool) {
	typeName, strct, pos := lv.resolveLiteralType()
	if strct == nil {
		return lit, false
	}

	s := lv.processor.ResolveStruct(lv.pass.Fset, typeName, strct, pos, lv.pass.Pkg)
	if s == nil {
		return lit, false
	}

	dirs := lv.useSiteDirectives()

	return literal{
		strct:    s,
		ignored:  dirs.Contains(directive.Ignore),
		enforced: dirs.Contains(directive.Enforce),
	}, true
}

func (lv literalVisitor) useSiteDirectives() directive.Directives {
	var dirs directive.Directives

	for _, node := range slices.Backward(lv.stack) {
		if !carriesUseSiteDirective(node) {
			break
		}

		found := lv.processor.Directives().LookupPos(lv.pass.Fset, node.Pos())

		for _, d := range found {
			if !dirs.Contains(d) {
				dirs = append(dirs, d)
			}
		}

		if _, isStatement := node.(ast.Stmt); isStatement {
			break
		}
	}

	return dirs
}

func carriesUseSiteDirective(node ast.Node) bool {
	switch node.(type) {
	case ast.Expr, ast.Spec, ast.Decl, ast.Stmt:
		return true

	default:
		return false
	}
}

func (lv literalVisitor) resolveLiteralType() (name *types.TypeName, strct *types.Struct, pos token.Pos) {
	typ := lv.pass.TypesInfo.TypeOf(lv.lit)

	name = typeNameOf(typ)

	if ptr, ok := types.Unalias(typ).Underlying().(*types.Pointer); ok {
		typ = ptr.Elem()

		if name == nil {
			name = typeNameOf(typ)
		}
	}

	typ = types.Unalias(typ)

	switch t := typ.(type) {
	case *types.Named:
		var ok bool

		if strct, ok = t.Origin().Underlying().(*types.Struct); !ok {
			return nil, nil, token.NoPos
		}

		return name, strct, name.Pos()

	case *types.TypeParam:

		if strct = coreStruct(lv.pass.Fset, lv.processor.Directives(), t); strct == nil {
			return nil, nil, token.NoPos
		}

		return name, strct, token.NoPos

	case *types.Struct:

		if name != nil {
			return name, t, name.Pos()
		}

		return name, t, lv.findAnonymousStructPos()

	default:
		return nil, nil, token.NoPos
	}
}

func typeNameOf(typ types.Type) *types.TypeName {
	switch t := typ.(type) {
	case *types.Alias:
		return t.Obj()

	case *types.Named:
		return t.Obj()

	case *types.TypeParam:
		return t.Obj()

	default:
		return nil
	}
}

func coreStruct(fset *token.FileSet, directives *directive.Scanner, tp *types.TypeParam) *types.Struct {
	r := coreResolver{
		fset:       fset,
		directives: directives,
		walking:    map[*types.Interface]bool{},
		done:       map[*types.Interface]coreResult{},
	}

	strct, _ := r.constraintCore(tp.Constraint())

	return strct
}

type coreResolver struct {
	fset *token.FileSet

	directives *directive.Scanner
	walking    map[*types.Interface]bool
	done       map[*types.Interface]coreResult
}

type coreResult struct {
	core *types.Struct
	ok   bool
}

func (r coreResolver) constraintCore(typ types.Type) (core *types.Struct, ok bool) {
	iface, isIface := typ.Underlying().(*types.Interface)
	if !isIface {
		return nil, false
	}

	if r.walking[iface] {
		return nil, true
	}

	if res, walked := r.done[iface]; walked {
		return res.core, res.ok
	}

	r.walking[iface] = true

	defer func() {
		delete(r.walking, iface)

		r.done[iface] = coreResult{core: core, ok: ok}
	}()

	for embedded := range iface.EmbeddedTypes() {
		for _, term := range unionTerms(embedded) {
			strct, termOK := r.termCore(term)
			if !termOK {
				return nil, false
			}

			if strct == nil {
				continue
			}

			if core != nil && !r.sameCore(core, strct) {
				return nil, false
			}

			core = strct
		}
	}

	return core, true
}

func (r coreResolver) sameCore(a, b *types.Struct) bool {
	if a == b {
		return true
	}

	if !types.Identical(a, b) {
		return false
	}

	if r.directives == nil {
		return true
	}

	for i := range a.NumFields() {
		if r.fieldOptionality(a.Field(i)) != r.fieldOptionality(b.Field(i)) {
			return false
		}
	}

	return true
}

func (r coreResolver) fieldOptionality(f *types.Var) directive.Optionality {
	return r.directives.LookupPos(r.fset, f.Pos()).Optionality()
}

func (r coreResolver) termCore(term types.Type) (*types.Struct, bool) {
	if _, ok := term.Underlying().(*types.Interface); ok {
		return r.constraintCore(term)
	}

	strct, ok := term.Underlying().(*types.Struct)

	return strct, ok
}

func unionTerms(typ types.Type) []types.Type {
	union, ok := typ.(*types.Union)
	if !ok {
		return []types.Type{typ}
	}

	terms := make([]types.Type, 0, union.Len())

	for term := range union.Terms() {
		terms = append(terms, term.Type())
	}

	return terms
}

func (lv literalVisitor) findAnonymousStructPos() token.Pos {
	if lv.lit.Type != nil {
		if st, ok := lv.lit.Type.(*ast.StructType); ok {
			return st.Struct
		}

		return token.NoPos
	}

	mapKey := false

	for i := len(lv.stack) - 2; i >= 0; i-- {
		switch parent := lv.stack[i].(type) {
		case *ast.KeyValueExpr:
			mapKey = parent.Key == lv.stack[i+1]

			continue

		case *ast.CompositeLit:
			return structPosFromType(parent.Type, mapKey)

		default:
			return token.NoPos
		}
	}

	return token.NoPos
}

func structPosFromType(typ ast.Expr, mapKey bool) token.Pos {
	if typ == nil {
		return token.NoPos
	}

	switch t := typ.(type) {
	case *ast.ArrayType:
		return structPosFromExpr(t.Elt)

	case *ast.MapType:
		if mapKey {
			return structPosFromExpr(t.Key)
		}

		return structPosFromExpr(t.Value)
	}

	return token.NoPos
}

func structPosFromExpr(expr ast.Expr) token.Pos {
	if star, ok := expr.(*ast.StarExpr); ok {
		expr = star.X
	}

	if st, ok := expr.(*ast.StructType); ok {
		return st.Struct
	}

	return token.NoPos
}

func (lv literalVisitor) checkEmptyAllowed(s *structure.Struct) bool {
	if lv.config.AllowEmpty {
		return true
	}

	if s.AllowEmptyDecl {
		return true
	}

	if ret, ok := lv.getParentReturnStmt(); ok {
		if lv.config.AllowEmptyReturns {
			return true
		}

		if lv.isErrorReturnStatement(ret) {
			return true
		}
	}

	if lv.isChildOfVariableDeclaration() && lv.config.AllowEmptyDeclarations {
		return true
	}

	if lv.config.AllowEmptyBlankAssignments && lv.isBlankAssignment() {
		return true
	}

	return false
}

func (lv literalVisitor) checkLiteral(lit literal) (*token.Pos, string) {
	if !lit.shouldCheck(lv.config.ExplicitMode) {
		return nil, ""
	}

	strct := lit.strct

	missingFields := strct.SkippedFields(lv.lit, lv.pass.Pkg.Path(), lv.canNamePromoted())

	if len(missingFields) == 0 {
		return nil, ""
	}

	pos := lv.lit.Pos()

	displayName := strct.PackageName + "." + strct.Name

	if len(missingFields) == 1 {
		return &pos, fmt.Sprintf("%s is missing field %s", displayName, structure.FormatFieldNames(missingFields))
	}

	return &pos, fmt.Sprintf("%s is missing fields %s", displayName, structure.FormatFieldNames(missingFields))
}

const promotedKeysVersion = "go1.27"

func (lv literalVisitor) canNamePromoted() bool {
	return canNamePromotedIn(lv.fileGoVersion())
}

func canNamePromotedIn(goVersion string) bool {
	return !version.IsValid(goVersion) || version.Compare(goVersion, promotedKeysVersion) >= 0
}

func (lv literalVisitor) fileGoVersion() string {
	if len(lv.stack) > 0 {
		if file, ok := lv.stack[0].(*ast.File); ok {
			if v := lv.pass.TypesInfo.FileVersions[file]; v != "" {
				return v
			}
		}
	}

	return lv.pass.Pkg.GoVersion()
}

func (lv literalVisitor) enclosingOfLiteral() (parent ast.Node, child ast.Expr) {
	child = lv.lit

	for i := len(lv.stack) - 1; i > 0; i-- {
		switch p := lv.stack[i-1].(type) {
		case *ast.ParenExpr:
			child = p

			continue

		case *ast.UnaryExpr:
			if p.Op == token.AND {
				child = p

				continue
			}

			return nil, nil

		default:
			return p, child
		}
	}

	return nil, nil
}

func (lv literalVisitor) isChildOfVariableDeclaration() bool {
	parent, _ := lv.enclosingOfLiteral()

	switch p := parent.(type) {
	case *ast.AssignStmt:
		return p.Tok == token.DEFINE

	case *ast.ValueSpec:
		return true

	default:
		return false
	}
}

func (lv literalVisitor) isBlankAssignment() bool {
	parent, child := lv.enclosingOfLiteral()

	switch p := parent.(type) {
	case *ast.ValueSpec:
		i := slices.Index(p.Values, child)

		return i >= 0 && i < len(p.Names) && isBlank(p.Names[i])

	case *ast.AssignStmt:
		i := slices.Index(p.Rhs, child)

		return i >= 0 && i < len(p.Lhs) && isBlank(p.Lhs[i])

	default:
		return false
	}
}

func isBlank(expr ast.Expr) bool {
	ident, ok := unparen(expr).(*ast.Ident)

	return ok && ident.Name == "_"
}

func (lv literalVisitor) getParentReturnStmt() (*ast.ReturnStmt, bool) {
	parent, _ := lv.enclosingOfLiteral()

	ret, ok := parent.(*ast.ReturnStmt)

	return ret, ok
}

var builtinErrorInterface = types.Universe.Lookup("error").Type().Underlying().(*types.Interface)

func (lv literalVisitor) isErrorReturnStatement(n *ast.ReturnStmt) bool {
	if len(n.Results) == 0 {
		return false
	}

	for _, ri := range slices.Backward(n.Results) {
		ri = unparen(ri)

		if ri == lv.lit {
			continue
		}

		switch ri := ri.(type) {
		case *ast.Ident:
			if ri.Name == "nil" {
				continue
			}

		case *ast.UnaryExpr:
			if unparen(ri.X) == lv.lit {
				continue
			}

		default:
		}

		resultType := lv.pass.TypesInfo.TypeOf(ri)
		if resultType != nil && types.Implements(resultType, builtinErrorInterface) {
			return true
		}
	}

	return false
}

func unparen(expr ast.Expr) ast.Expr {
	for {
		paren, ok := expr.(*ast.ParenExpr)
		if !ok {
			return expr
		}

		expr = paren.X
	}
}
