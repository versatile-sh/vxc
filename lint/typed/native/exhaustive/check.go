package exhaustive

import (
	"cmp"
	"fmt"
	"go/ast"
	"go/types"
	"maps"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/ast/inspector"
)

func checkSwitch(pass *analysis.Pass, sw *ast.SwitchStmt, comments []*ast.CommentGroup, opts *options) {
	directives, err := parseDirectives(comments)
	if err != nil {
		pass.Reportf(sw.Pos(), "error parsing comment directives: %s", err)
		return
	}
	if opts.checkEnforceOnly && !directives[dirEnforce] {
		return
	}
	if directives[dirIgnore] {
		return
	}

	skip := func(reason string) {
		if directives[dirEnforce] {
			pass.Reportf(sw.Pos(), "enforce directive present and expression switch not checked: %s", reason)
		}
	}

	if sw.Tag == nil {
		skip("no switch expression")
		return
	}

	enums := pass.ResultOf[opts.enumerated].(enumResult)
	_, cs, ok := knownEnumeratedType(enums, pass.TypesInfo.TypeOf(sw.Tag))
	if !ok {
		skip("switch expression type is not an enumerated type")
		return
	}

	if !directives[dirEnforce] {
		if tn, ok := hasTypeName(pass.TypesInfo.TypeOf(sw.Tag)); ok && !proceedInclExclPatterns(tn, opts) {
			return
		}
	}

	reportMissingDefault := opts.requireDefaultCase
	if v, ok := directives[dirDefrequire]; ok {
		reportMissingDefault = v
	}

	need := needValues(pass.Pkg, cs, opts)
	for _, cc := range sw.Body.List {
		cc := cc.(*ast.CaseClause)
		if cc.List == nil {
			reportMissingDefault = false
			if opts.defaultCaseExhaustive {
				clear(need)
				break
			}
		}
		for _, expr := range cc.List {
			tv, ok := pass.TypesInfo.Types[expr]
			if !ok {
				continue
			}
			if tv.Value != nil {
				delete(need, tv.Value.ExactString())
			}
		}
	}
	if reportMissingDefault {
		pass.Reportf(sw.Pos(), "missing default case")
	}
	if len(need) != 0 {
		pass.Reportf(sw.Pos(), "missing cases in expression switch: %s", formatMissingNames(pass.Pkg, need))
	}
}

func hasTypeName(t types.Type) (*types.TypeName, bool) {
	switch t := t.(type) {
	case *types.Alias:
		return t.Obj(), true
	case *types.Named:
		return t.Obj(), true
	case *types.TypeParam:
		return t.Obj(), true
	default:
		return nil, false
	}
}

var universeError = types.Universe.Lookup("error")

type typeSwitchState struct {
	impl map[*types.Interface]map[tp]struct{}

	identical map[tp][]tp
}

type tp struct {
	*types.TypeName
	pointer bool
}

func (t tp) String() string {
	return fmt.Sprintf("{%v %v}", t.Type(), t.pointer)
}

func checkTypeSwitch(pass *analysis.Pass, sw *ast.TypeSwitchStmt, comments []*ast.CommentGroup, ch *typeSwitchState, opts *options) {
	directives, err := parseDirectives(comments)
	if err != nil {
		pass.Reportf(sw.Pos(), "error parsing comment directives: %s", err)
		return
	}
	if opts.checkEnforceOnly && !directives[dirEnforce] {
		return
	}
	if directives[dirIgnore] {
		return
	}

	skip := func(reason string) {
		if directives[dirEnforce] {
			pass.Reportf(sw.Pos(), "enforce directive present and type switch not checked: %s", reason)
		}
	}

	var swExpr ast.Expr
	switch n := sw.Assign.(type) {
	case *ast.ExprStmt:
		swExpr = ast.Unparen(n.X).(*ast.TypeAssertExpr).X
	case *ast.AssignStmt:
		swExpr = ast.Unparen(n.Rhs[0]).(*ast.TypeAssertExpr).X
	default:
		pass.Reportf(sw.Assign.Pos(), "unsupported type switch syntax (%T)", n)
		return
	}

	swInterface, ok := pass.TypesInfo.TypeOf(swExpr).Underlying().(*types.Interface)
	if !ok || !swInterface.IsMethodSet() {

		skip("expression in type assertion is not basic interface")
		return
	}

	if !directives[dirEnforce] {
		tn, ok := hasTypeName(pass.TypesInfo.TypeOf(swExpr))
		if ok && !proceedInclExclPatterns(tn, opts) {
			return
		}

		if swInterface.Empty() {
			return
		}

		if ok && tn == universeError {
			return
		}
	}

	r := pass.ResultOf[finderAnalyzer].(*finderResult)
	computeImplements(ch, r, swInterface)
	computeTypeRelations(ch, r)
	need := needTypes(pass.Pkg, ch, swInterface, opts)

	reportMissingNil := opts.requireCaseNil

	for _, cc := range sw.Body.List {
		cc := cc.(*ast.CaseClause)
		if cc.List == nil {
			if opts.defaultCaseExhaustive {
				reportMissingNil = false
				clear(need)
				break
			}
		}
		for _, expr := range cc.List {
			t := pass.TypesInfo.TypeOf(expr)
			if t == nil {
				continue
			}
			if t == types.Typ[types.UntypedNil] {
				reportMissingNil = false
			}

			switch t := types.Unalias(t).(type) {
			case *types.Named:
				n := t
				delete(need, tp{n.Obj(), false})
			case *types.Pointer:
				if n, ok := types.Unalias(t.Elem()).(*types.Named); ok {
					delete(need, tp{n.Obj(), true})
				}
			}
		}
	}

	if reportMissingNil || len(need) != 0 {
		pass.Reportf(sw.Pos(), "missing cases in type switch: %s", formatMissingTypes(pass.Pkg, need, reportMissingNil))
	}
}

func computeImplements(ch *typeSwitchState, r *finderResult, swInterface *types.Interface) {
	if _, ok := ch.impl[swInterface]; ok {
		return
	}

	if ch.impl == nil {
		ch.impl = make(map[*types.Interface]map[tp]struct{})
	}
	ch.impl[swInterface] = make(map[tp]struct{})

	add := func(d tp) {
		ch.impl[swInterface][d] = struct{}{}
	}

	for tn := range r.TypeDecls {
		switch t := types.Unalias(tn.Type()).(type) {
		case *types.Named:
			n := t

			if !underlyingIs[*types.Interface](n) {
				if types.Implements(types.NewPointer(n), swInterface) {
					add(tp{n.Obj(), true})
				}
				if types.Implements(n, swInterface) {
					add(tp{n.Obj(), false})
				}
			}
		case *types.Pointer:
			if n, ok := types.Unalias(t.Elem()).(*types.Named); ok && !underlyingIs[*types.Interface](n) && types.Implements(types.NewPointer(n), swInterface) {
				add(tp{n.Obj(), true})
			}
		}
	}
}

func computeTypeRelations(ch *typeSwitchState, r *finderResult) {
	if ch.identical != nil {
		return
	}

	ch.identical = make(map[tp][]tp, len(r.TypeDecls))
	add := func(root, t2 tp) {
		ch.identical[root] = append(ch.identical[root], t2)
	}

	for tn := range r.TypeDecls {
		switch t := tn.Type().(type) {
		case *types.Alias:
			switch tt := types.Unalias(t).(type) {
			case *types.Named:
				n := tt
				add(tp{n.Obj(), false}, tp{tn, false})
				add(tp{n.Obj(), true}, tp{tn, true})
			case *types.Pointer:
				if n, ok := types.Unalias(tt.Elem()).(*types.Named); ok {
					add(tp{n.Obj(), true}, tp{tn, false})
				}
			}
		case *types.Named:
			n := t
			add(tp{n.Obj(), false}, tp{tn, false})
			add(tp{n.Obj(), true}, tp{tn, true})
		default:
			panic(fmt.Sprintf("internal error: unexpected type %T", t))
		}
	}
}

func underlyingIs[T types.Type](n *types.Named) bool {
	_, ok := n.Underlying().(T)
	return ok
}

func knownEnumeratedType(enums enumResult, t types.Type) (*types.Named, []*types.Const, bool) {
	for {
		switch concrete := t.(type) {
		case *types.Array,
			*types.Basic,
			*types.Chan,
			*types.Interface,
			*types.Map,
			*types.Pointer,
			*types.Signature,
			*types.Slice,
			*types.Struct,
			*types.Tuple,
			*types.TypeParam,
			*types.Union:
			return nil, nil, false
		case *types.Alias:
			t = concrete.Rhs()
		case *types.Named:
			v, ok := enums[concrete]
			if ok {
				return concrete, v, true
			}

			_, isNamed := concrete.Underlying().(*types.Named)
			assert(!isNamed)
			t = concrete.Underlying()
		default:

			return nil, nil, false
		}
	}
}

func needValues(currentPkg *types.Package, cs []*types.Const, opts *options) map[string][]*types.Const {
	ret := make(map[string][]*types.Const)
	for _, c := range cs {
		if c.Pkg() != currentPkg && !c.Exported() {
			continue
		}
		if isPkgLevel(c) && matchAny(opts.excludeConstPatterns, fullname(c)) {
			continue
		}
		ret[c.Val().ExactString()] = append(ret[c.Val().ExactString()], c)
	}
	return ret
}

func needTypes(currentPkg *types.Package, ch *typeSwitchState, swInterface *types.Interface, opts *options) map[tp][]tp {
	ret := make(map[tp][]tp, len(ch.impl[swInterface]))
	for t := range ch.impl[swInterface] {
		for _, name := range ch.identical[t] {
			if name.Pkg() != currentPkg && !name.Exported() {
				continue
			}
			ret[t] = append(ret[t], name)
		}
	}
	return ret
}

func formatMissingNames(currentPkg *types.Package, missing map[string][]*types.Const) string {

	groups := make([][]*types.Const, len(missing))
	i := 0
	for _, cs := range missing {
		assert(len(cs) != 0)
		cs := slices.Clone(cs)
		slices.SortFunc(cs, func(a, b *types.Const) int { return cmp.Compare(a.Pos(), b.Pos()) })
		groups[i] = cs
		i++
	}
	slices.SortFunc(groups, func(a, b []*types.Const) int { return cmp.Compare(a[0].Pos(), b[0].Pos()) })

	var buf strings.Builder
	for i, g := range groups {
		for i, c := range g {
			buf.WriteString(nameString(currentPkg, c))
			if i != len(g)-1 {
				buf.WriteString("|")
			}
		}
		if i != len(groups)-1 {
			buf.WriteString(", ")
		}
	}
	return buf.String()
}

func formatMissingTypes(currentPkg *types.Package, missing map[tp][]tp, missingNil bool) string {
	type group struct {
		t     tp
		names []tp
	}

	cmpfn := func(a, b tp) int {
		switch {
		case !a.IsAlias() && b.IsAlias():
			return -1
		case a.IsAlias() && !b.IsAlias():
			return 1
		}
		switch {
		case a.Pkg() == nil && b.Pkg() != nil:
			return -1
		case a.Pkg() != nil && b.Pkg() == nil:
			return 1
		case a.Pkg() == currentPkg && b.Pkg() != currentPkg:
			return -1
		case a.Pkg() != currentPkg && b.Pkg() == currentPkg:
			return 1
		case a.Pkg() != b.Pkg():
			return cmp.Compare(a.Pkg().Path(), b.Pkg().Path())
		}
		if a.Name() != b.Name() {
			return cmp.Compare(a.Name(), b.Name())
		}
		switch {
		case !a.pointer && b.pointer:
			return -1
		case a.pointer && !b.pointer:
			return 1
		}
		return 0
	}

	tpString := func(t tp) string {
		if t.pointer {
			return "*" + nameString(currentPkg, t)
		}
		return nameString(currentPkg, t)
	}

	groups := make([]group, len(missing))
	i := 0
	for t, names := range missing {
		names := slices.Clone(names)
		slices.SortFunc(names, cmpfn)
		groups[i] = group{t, names}
		i++
	}
	slices.SortFunc(groups, func(a, b group) int { return cmpfn(a.t, b.t) })

	var buf strings.Builder
	if missingNil {
		buf.WriteString("nil")
		if len(groups) > 0 {
			buf.WriteString(", ")
		}
	}
	for i, g := range groups {
		wrote := false
		for _, tt := range g.names {
			if wrote {
				buf.WriteString(" or ")
			}
			buf.WriteString(tpString(tt))
			wrote = true
		}
		if i != len(groups)-1 {
			buf.WriteString(", ")
		}
	}
	return buf.String()
}

func proceedInclExclPatterns(obj types.Object, opts *options) bool {
	if len(opts.includeTypePatterns) != 0 {
		if isPkgLevel(obj) && matchAny(opts.includeTypePatterns, fullname(obj)) {
			return true
		}

		return false
	}

	if isPkgLevel(obj) && matchAny(opts.excludeTypePatterns, fullname(obj)) {
		return false
	}
	return true
}

func checkMapLiteral(pass *analysis.Pass, compLit *ast.CompositeLit, comments []*ast.CommentGroup, opts *options) {
	mapType, ok := unpointer(pass.TypesInfo.Types[compLit].Type.Underlying()).(*types.Map)
	if !ok {
		return
	}

	directives, err := parseDirectives(comments)
	if err != nil {
		pass.Reportf(compLit.Pos(), "error parsing comment directives: %s", err)
		return
	}
	if opts.checkEnforceOnly && !directives[dirEnforce] {
		return
	}
	if directives[dirIgnore] {
		return
	}

	skip := func(reason string) {
		if directives[dirEnforce] {
			pass.Reportf(compLit.Pos(), "enforce directive present and map literal not checked: %s", reason)
		}
	}

	enums := pass.ResultOf[opts.enumerated].(enumResult)
	_, cs, ok := knownEnumeratedType(enums, mapType.Key())
	if !ok {
		skip("key type is not an enumerated type")
		return
	}

	if !directives[dirEnforce] {
		if tn, ok := hasTypeName(mapType.Key()); ok && !proceedInclExclPatterns(tn, opts) {
			return
		}
	}

	need := needValues(pass.Pkg, cs, opts)
	for _, elt := range compLit.Elts {
		kv, ok := elt.(*ast.KeyValueExpr)
		if !ok {
			continue
		}
		tv, ok := pass.TypesInfo.Types[kv.Key]
		if !ok {
			continue
		}
		if tv.Value != nil {
			delete(need, tv.Value.ExactString())
		}
	}
	if len(need) != 0 {
		pass.Reportf(compLit.Pos(), "missing keys in map literal: %s", formatMissingNames(pass.Pkg, need))
	}
}

func unpointer(t types.Type) types.Type {
	for {
		switch a := t.(type) {
		case *types.Pointer:
			t = a.Elem()
		default:
			return t
		}
	}
}

func compositeLitComments(pass *analysis.Pass, comments ast.CommentMap, c inspector.Cursor) []*ast.CommentGroup {
	ret := make(map[*ast.CommentGroup]struct{})
	add := func(gs ...*ast.CommentGroup) {
		for _, g := range gs {
			if _, ok := ret[g]; ok {
				continue
			}
			ret[g] = struct{}{}
		}
	}
loop:
	for c := range c.Enclosing() {
		switch n := c.Node().(type) {
		case *ast.AssignStmt:
			add(comments[n]...)
			break loop
		case *ast.ValueSpec:
			add(n.Doc)
			add(n.Comment)
			add(comments[n]...)

		case *ast.GenDecl:
			add(n.Doc)
			add(comments[n]...)
			break loop
		}
	}
	return slices.Collect(maps.Keys(ret))
}

func nameString(currentPkg *types.Package, obj types.Object) string {
	if currentPkg != obj.Pkg() && obj.Pkg() != nil {
		return obj.Pkg().Name() + "." + obj.Name()
	} else {
		return obj.Name()
	}
}
