package exhaustive

import (
	"bytes"
	"cmp"
	"fmt"
	"go/ast"
	"go/types"
	"maps"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"
)

func checkExprSwitch(pass *analysis.Pass, sw *ast.SwitchStmt, comments []*ast.CommentGroup, opts *options) {
	directives, proceed, err := proceedCommentDirectives(comments, opts)
	if err != nil {
		pass.Reportf(sw.Pos(), "%s", err)
		return
	}
	if !proceed {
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

	r := pass.ResultOf[opts.enumerated].(enumResult)
	_, cs, ok := isEnumeratedType(r, pass.TypesInfo.TypeOf(sw.Tag))
	if !ok {
		skip("switch expression type is not an enumerated type")
		return
	}

	if !directives[dirEnforce] {
		if tn, ok := hasTypeName(pass.TypesInfo.TypeOf(sw.Tag)); ok && !proceedInclExclPatterns(tn, opts) {
			return
		}
	}

	need := needValues(pass.Pkg, cs, opts)

	for _, cc := range sw.Body.List {
		cc := cc.(*ast.CaseClause)
		if cc.List == nil {
			if opts.defaultCaseExhaustive {
				clear(need)
				break
			}
			continue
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

	if len(need) != 0 {
		pass.Reportf(sw.Pos(), "missing cases in expression switch: %s", formatMissingConstants(pass.Pkg, need))
	}

	checkDefault := func() bool {
		if v, ok := directives[dirDefrequire]; ok {
			return v
		}
		return opts.requireDefaultCase
	}()
	if checkDefault {
		checkHasDefaultCase(pass, sw)
	}
}

func checkHasDefaultCase(pass *analysis.Pass, sw *ast.SwitchStmt) {
	foundDefault := false
	for _, cc := range sw.Body.List {
		if cc.(*ast.CaseClause).List == nil {
			foundDefault = true
			break
		}
	}
	if !foundDefault {
		pass.Reportf(sw.Pos(), "missing default case")
	}
}

type typeSwitchState struct {
	impl map[*types.Interface]map[implementer]struct{}

	identical map[tp][]tp
}

type tp struct {
	typename *types.TypeName
	pointer  bool
}

type implementer struct {
	named   *types.Named
	pointer bool
}

func (t *implementer) Type() types.Type {
	if t.pointer {
		return types.NewPointer(t.named)
	}
	return t.named
}

var universeError = types.Universe.Lookup("error")

func checkTypeSwitch(pass *analysis.Pass, sw *ast.TypeSwitchStmt, comments []*ast.CommentGroup, ch *typeSwitchState, opts *options) {
	directives, proceed, err := proceedCommentDirectives(comments, opts)
	if err != nil {
		pass.Reportf(sw.Pos(), "%s", err)
		return
	}
	if !proceed {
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
		pass.Reportf(sw.Assign.Pos(), "unsupported type switch syntax (node type %T)", n)
		return
	}

	swInterface, ok := pass.TypesInfo.TypeOf(swExpr).Underlying().(*types.Interface)
	if !ok || !swInterface.IsMethodSet() {
		skip("unsupported switch expression type")
		return
	}

	if !directives[dirEnforce] {
		tn, ok := hasTypeName(pass.TypesInfo.TypeOf(swExpr))
		if ok && !proceedInclExclPatterns(tn, opts) {
			return
		}
	}

	checkMissingCases := func() bool {
		if swInterface.Empty() {
			skip("unsupported switch expression type: empty interface")
			return false
		}
		if !directives[dirEnforce] {
			tn, ok := hasTypeName(types.Unalias(pass.TypesInfo.TypeOf(swExpr)))
			if ok && tn == universeError {
				return false
			}
		}
		return true
	}()

	if checkMissingCases {
		checkTypeSwitchCases(pass, sw, swInterface, ch, opts)
	}

	checkTypeSwitchIneff(pass, sw)
}

func checkTypeSwitchCases(pass *analysis.Pass, sw *ast.TypeSwitchStmt, swInterface *types.Interface, ch *typeSwitchState, opts *options) {
	r := pass.ResultOf[finderAnalyzer].(*finderResult)
	computeImplements(ch, r, swInterface)
	computeTypeRelations(ch, r)
	need := needTypes(pass.Pkg, swInterface, ch)

	reportMissingNil := opts.requireNilCase

	for _, cc := range sw.Body.List {
		cc := cc.(*ast.CaseClause)
		if cc.List == nil {
			if opts.defaultCaseExhaustive {
				reportMissingNil = false
				clear(need)
				break
			}
			continue
		}

		for _, caseExpr := range cc.List {
			caseType := pass.TypesInfo.TypeOf(caseExpr)
			if caseType == nil {
				continue
			}

			if caseType == types.Typ[types.UntypedNil] {
				reportMissingNil = false
			}

			if caseIntf, typeParam, ok := interfaceTypeOf(caseType); ok {
				if !typeParam {
					for k := range need {
						if types.Implements(k.Type(), caseIntf) {
							delete(need, k)
						}
					}
				}
				continue
			}

			switch t := types.Unalias(caseType).(type) {
			case *types.Named:
				n := t
				if n.TypeParams() == nil {
					delete(need, implementer{n.Origin(), false})
				}
			case *types.Pointer:
				if n, ok := types.Unalias(t.Elem()).(*types.Named); ok {
					if n.TypeParams() == nil {
						delete(need, implementer{n.Origin(), true})
					}
				}
			}
		}
	}

	if reportMissingNil || len(need) != 0 {
		m := make(map[implementer][]tp, len(need))
		for t := range need {
			for _, tt := range ch.identical[tp{t.named.Obj(), t.pointer}] {
				if !canAccessTypeName(pass.Pkg, tt.typename) {
					continue
				}
				m[t] = append(m[t], tt)
			}
		}
		pass.Reportf(sw.Pos(), "missing cases in type switch: %s", formatMissingTypes(pass.Pkg, m, reportMissingNil))
	}
}

func checkTypeSwitchIneff(pass *analysis.Pass, sw *ast.TypeSwitchStmt) {
	type intfcase struct {
		intf      *types.Interface
		typeParam bool
		expr      ast.Expr
	}

	ineffectualOrder := func(e intfcase, currentCaseType types.Type) bool {
		if e.typeParam {
			return false
		}
		return types.Implements(currentCaseType, e.intf)
	}

	var earlierIntfs []intfcase
	var currentIntfs []intfcase
	ineffectual := make(map[ast.Expr]bool)

	for _, cc := range sw.Body.List {
		currentIntfs = currentIntfs[:0]
		for _, caseExpr := range cc.(*ast.CaseClause).List {
			caseType := pass.TypesInfo.TypeOf(caseExpr)
			if caseType == nil {
				continue
			}
			i, typeParam, ok := interfaceTypeOf(caseType)
			if ok {
				currentIntfs = append(currentIntfs, intfcase{i, typeParam, caseExpr})
			}
			for _, e := range earlierIntfs {
				if ineffectualOrder(e, caseType) {
					ineffectual[caseExpr] = true
					if !ineffectual[e.expr] {
						pass.Reportf(caseExpr.Pos(), "order of cases makes it impossible to match type %s in the case (due to type %s in earlier case)", formatExpr(caseExpr), formatExpr(e.expr))
					}
				}
			}
		}
		earlierIntfs = append(earlierIntfs, currentIntfs...)
	}
}

func underlyingIs[T types.Type](t types.Type) bool {
	_, ok := t.Underlying().(T)
	return ok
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

func interfaceTypeOf(t types.Type) (_ *types.Interface, typeParam bool, ok bool) {
	t = types.Unalias(t)
	switch t := t.(type) {
	case *types.TypeParam:
		return t.Constraint().Underlying().(*types.Interface), true, true
	default:
		if v, ok := t.Underlying().(*types.Interface); ok {
			return v, false, true
		}
		return nil, false, false
	}
}

func aliasDenotesDefinedType(a *types.Alias, maxpointer int) (success bool, defined *types.Named, pointers int) {
	var t types.Type = a
	npointer := 0
	for {
		switch s := t.(type) {
		case *types.Alias:
			t = s.Rhs()
		case *types.Pointer:
			npointer += 1
			if npointer > maxpointer {
				return false, nil, 0
			}
			t = s.Elem()
		case *types.Named:
			return true, s, npointer
		default:
			return false, nil, 0
		}
	}
}

func computeImplements(ch *typeSwitchState, r *finderResult, intf *types.Interface) {
	if _, ok := ch.impl[intf]; ok {
		return
	}

	if !intf.IsMethodSet() {
		panic("interface not fully described by method set")
	}

	if intf.Empty() {
		panic("empty interface")
	}

	if ch.impl == nil {
		ch.impl = make(map[*types.Interface]map[implementer]struct{})
	}
	ch.impl[intf] = make(map[implementer]struct{})

	add := func(d implementer) {
		ch.impl[intf][d] = struct{}{}
	}

	maybeAdd := func(n *types.Named, pointer bool) {
		if underlyingIs[*types.Interface](n) {
			return
		}
		if n.TypeParams() != nil {
			return
		}
		var n1 types.Type
		if pointer {
			n1 = types.NewPointer(n)
		} else {
			n1 = n
		}
		if !types.Implements(n1, intf) {
			return
		}
		add(implementer{n, pointer})
	}

	for tn := range r.TypeDecls() {
		switch t := types.Unalias(tn.Type()).(type) {
		case *types.Named:
			n := t
			maybeAdd(n, true)
			maybeAdd(n, false)
		case *types.Pointer:
			if n, ok := types.Unalias(t.Elem()).(*types.Named); ok {
				maybeAdd(n, true)
			}
		}
	}
}

func computeTypeRelations(ch *typeSwitchState, r *finderResult) {
	if ch.identical != nil {
		return
	}
	ch.identical = make(map[tp][]tp, len(r.TypeDecls()))

	add := func(t0 tp, t1 tp) {
		ch.identical[t0] = append(ch.identical[t0], t1)
	}

	for tn := range r.TypeDecls() {
		switch t := tn.Type().(type) {
		case *types.Alias:
			success, defined, pointers := aliasDenotesDefinedType(t, 1)
			if !success {
				continue
			}
			if underlyingIs[*types.Interface](defined) {
				continue
			}
			if defined.TypeParams() != nil {
				continue
			}
			if pointers == 0 {
				add(tp{defined.Obj(), false}, tp{tn, false})
				add(tp{defined.Obj(), true}, tp{tn, true})
			} else {
				add(tp{defined.Obj(), true}, tp{tn, false})
			}
		case *types.Named:
			n := t
			if underlyingIs[*types.Interface](n) {
				continue
			}
			if n.TypeParams() != nil {
				continue
			}
			add(tp{n.Obj(), false}, tp{tn, false})
			add(tp{n.Obj(), true}, tp{tn, true})
		default:
			panic(fmt.Sprintf("internal error: unexpected type %T", t))
		}
	}
}

func isEnumeratedType(enums enumResult, t types.Type) (*types.Named, []*types.Const, bool) {
	for {
		switch s := t.(type) {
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
			t = s.Rhs()
		case *types.Named:
			v, ok := enums()[s]
			if ok {
				return s, v, true
			}
			if _, ok := s.Underlying().(*types.Named); ok {
				panic("(*types.Named).Underlying() unexpectedly a *types.Named type")
			}
			t = s.Underlying()
		default:
			return nil, nil, false
		}
	}
}

func needValues(currpkg *types.Package, cs []*types.Const, opts *options) map[string][]*types.Const {
	ret := make(map[string][]*types.Const, len(cs))
	for _, c := range cs {
		if !canAccessConst(currpkg, c) {
			continue
		}
		if isPkgLevel(c) && matchAny(opts.excludeConstPatterns, fullname(c)) {
			continue
		}
		ret[c.Val().ExactString()] = append(ret[c.Val().ExactString()], c)
	}
	return ret
}

func needTypes(currpkg *types.Package, swInterface *types.Interface, ch *typeSwitchState) map[implementer]struct{} {
	ret := make(map[implementer]struct{})
	for t := range ch.impl[swInterface] {
		for _, tt := range ch.identical[tp{t.named.Obj(), t.pointer}] {
			if !canAccessTypeName(currpkg, tt.typename) {
				continue
			}
			ret[t] = struct{}{}
			break
		}
	}
	return ret
}

func formatMissingConstants(currpkg *types.Package, missing map[string][]*types.Const) string {
	groups := make([][]*types.Const, 0, len(missing))
	for _, cs := range missing {
		cs := slices.Clone(cs)
		slices.SortFunc(cs, func(a, b *types.Const) int { return cmp.Compare(a.Pos(), b.Pos()) })
		groups = append(groups, cs)
	}
	slices.SortFunc(groups, func(a, b []*types.Const) int { return cmp.Compare(a[0].Pos(), b[0].Pos()) })

	var buf strings.Builder
	for i, g := range groups {
		for i, c := range g {
			buf.WriteString(formatObject(currpkg, c))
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

func formatMissingTypes(currpkg *types.Package, missing map[implementer][]tp, missingNil bool) string {
	makeGroups := func(missing map[implementer][]tp) [][]tp {
		cmp0 := func(a, b *types.TypeName) int {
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
			case a.Pkg() == currpkg && b.Pkg() != currpkg:
				return -1
			case a.Pkg() != currpkg && b.Pkg() == currpkg:
				return 1
			case a.Pkg() != b.Pkg():
				return cmp.Compare(a.Pkg().Path(), b.Pkg().Path())
			}
			if a.Name() != b.Name() {
				return cmp.Compare(a.Name(), b.Name())
			}
			return 0
		}
		cmp1 := func(a, b tp) int {
			if v := cmp0(a.typename, b.typename); v != 0 {
				return v
			}
			switch {
			case !a.pointer && b.pointer:
				return -1
			case a.pointer && !b.pointer:
				return 1
			}
			return 0
		}
		cmp2 := func(a, b implementer) int {
			if v := cmp0(a.named.Obj(), b.named.Obj()); v != 0 {
				return v
			}
			switch {
			case !a.pointer && b.pointer:
				return -1
			case a.pointer && !b.pointer:
				return 1
			}
			return 0
		}

		s := slices.SortedFunc(maps.Keys(missing), cmp2)
		groups := make([][]tp, 0, len(missing))
		for _, t := range s {
			g := missing[t]
			g = slices.Clone(g)
			slices.SortFunc(g, cmp1)
			groups = append(groups, g)
		}
		slices.SortFunc(groups, func(g1, g2 []tp) int { return cmp1(g1[0], g2[0]) })
		return groups
	}

	formatType := func(tt tp) string {
		var buf bytes.Buffer
		if tt.pointer {
			buf.WriteByte('*')
		}
		buf.WriteString(formatObject(currpkg, tt.typename))

		switch s := tt.typename.Type().(type) {
		case *types.Named:
		case *types.Alias:
			if s.TypeParams() != nil {
				buf.WriteString("[…]")
			}
		default:
			panic(fmt.Sprintf("internal error: unexpected type %T", tt))
		}

		return buf.String()
	}

	groups := makeGroups(missing)

	var buf strings.Builder
	if missingNil {
		buf.WriteString("nil")
		if len(groups) > 0 {
			buf.WriteString(", ")
		}
	}
	for i, g := range groups {
		wrote := false
		for _, tt := range g {
			if wrote {
				buf.WriteString(" or ")
			}
			buf.WriteString(formatType(tt))
			wrote = true
		}
		if i != len(groups)-1 {
			buf.WriteString(", ")
		}
	}
	return buf.String()
}

func proceedCommentDirectives(comments []*ast.CommentGroup, opts *options) (map[directive]bool, bool, error) {
	directives, err := parseDirectives(comments)
	if err != nil {
		return nil, false, fmt.Errorf("error parsing comment directives: %w", err)
	}
	if opts.checkEnforceOnly && !directives[dirEnforce] {
		return directives, false, nil
	}
	if directives[dirIgnore] {
		return directives, false, nil
	}
	return directives, true, nil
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

func checkMapLit(pass *analysis.Pass, compLit *ast.CompositeLit, comments []*ast.CommentGroup, opts *options) {
	mapType, ok := unpointer(pass.TypesInfo.Types[compLit].Type.Underlying()).(*types.Map)
	if !ok {
		return
	}

	directives, proceed, err := proceedCommentDirectives(comments, opts)
	if err != nil {
		pass.Reportf(compLit.Pos(), "%s", err)
		return
	}
	if !proceed {
		return
	}

	skip := func(reason string) {
		if directives[dirEnforce] {
			pass.Reportf(compLit.Pos(), "enforce directive present and map literal not checked: %s", reason)
		}
	}

	enums := pass.ResultOf[opts.enumerated].(enumResult)
	_, cs, ok := isEnumeratedType(enums, mapType.Key())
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
		pass.Reportf(compLit.Pos(), "missing keys in map literal: %s", formatMissingConstants(pass.Pkg, need))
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

func formatObject(currpkg *types.Package, obj types.Object) string {
	if obj.Pkg() == nil || currpkg == obj.Pkg() {
		return obj.Name()
	}
	if !isPkgLevel(obj) {
		panic("not a package-level object")
	}
	return obj.Pkg().Name() + "." + obj.Name()
}

func canAccessConst(currpkg *types.Package, obj *types.Const) bool {
	if obj.Pkg() == nil {
		return true
	}
	if obj.Pkg() == currpkg {
		return true
	}
	return ast.IsExported(obj.Name()) && isPkgLevel(obj)
}

func canAccessTypeName(currpkg *types.Package, obj *types.TypeName) bool {
	if obj.Pkg() == nil {
		return true
	}
	if obj.Pkg() == currpkg {
		return true
	}
	return ast.IsExported(obj.Name()) && isPkgLevel(obj)
}

func formatExpr(e ast.Expr) string {
	return types.ExprString(e)
}
