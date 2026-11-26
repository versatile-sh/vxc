// Package varnamelen is the varnamelen linter of github.com/blizzy78/varnamelen, owned by vxc: a variable whose name is
// too short for the lines it is used over, with golangci-lint's varnamelen settings.
package varnamelen

import (
	"cmp"
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"slices"
	"sort"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/versatile-sh/vxc/lint/typedapi"
)

const (
	defaultMaxDistance   = 5
	defaultMinNameLength = 3
)

type variable struct {
	name      string
	constant  bool
	typ       string
	assign    *ast.AssignStmt
	valueSpec *ast.ValueSpec
}

type parameter struct {
	name  string
	typ   string
	field *ast.Field
}

type typeParam struct {
	name  string
	typ   string
	field *ast.Field
}

type declaration struct {
	name     string
	constant bool
	typ      string
}

type importDeclaration struct {
	name string
	path string
	self bool
}

type fieldKind int

const (
	kindNone fieldKind = iota
	kindReceiver
	kindReturn
	kindTypeParam
	kindParam
)

type checker struct {
	maxDistance            int
	minNameLength          int
	ignoreNames            []string
	checkReceiver          bool
	checkReturn            bool
	ignoreTypeAssertOk     bool
	ignoreMapIndexOk       bool
	ignoreChannelReceiveOk bool
	ignoreDeclarations     []declaration
	checkTypeParameters    bool
}

var conventionalDecls = []declaration{
	parseDeclaration("ctx context.Context"),

	parseDeclaration("b *testing.B"),
	parseDeclaration("f *testing.F"),
	parseDeclaration("m *testing.M"),
	parseDeclaration("pb *testing.PB"),
	parseDeclaration("t *testing.T"),
	parseDeclaration("tb testing.TB"),
}

// Analyzer reports what the hosted varnamelen reports with its default settings.
var Analyzer = New(typedapi.VarnamelenSettings{})

// New returns the analyzer for the given settings; a distance or name length of zero or less keeps its default.
func New(s typedapi.VarnamelenSettings) *analysis.Analyzer {
	c := &checker{
		maxDistance:            orDefault(s.MaxDistance, defaultMaxDistance),
		minNameLength:          orDefault(s.MinNameLength, defaultMinNameLength),
		ignoreNames:            splitList(strings.Join(s.IgnoreNames, ",")),
		checkReceiver:          s.CheckReceiver,
		checkReturn:            s.CheckReturn,
		ignoreTypeAssertOk:     s.IgnoreTypeAssertOk,
		ignoreMapIndexOk:       s.IgnoreMapIndexOk,
		ignoreChannelReceiveOk: s.IgnoreChanRecvOk,
		ignoreDeclarations:     parseDeclarations(strings.Join(s.IgnoreDecls, ",")),
		checkTypeParameters:    s.CheckTypeParam,
	}
	return &analysis.Analyzer{
		Name: "varnamelen",
		Doc: "checks that the length of a variable's name matches its scope\n\n" +
			"A variable with a short name can be hard to use if the variable is used\n" +
			"over a longer span of lines of code. A longer variable name may be easier\n" +
			"to comprehend.",
		Run: func(pass *analysis.Pass) (any, error) {
			c.run(pass)
			return nil, nil
		},
		Requires: []*analysis.Analyzer{inspect.Analyzer},
	}
}

// Configure builds the analyzer from a linters.settings.varnamelen entry.
func Configure(m map[string]any) (a *analysis.Analyzer, err error) {
	s, err := typedapi.DecodeSettings[typedapi.VarnamelenSettings]("varnamelen", m)
	if err != nil {
		return nil, err
	}
	defer func() {
		if r := recover(); r != nil {
			a, err = nil, fmt.Errorf("ignore-decls: %v", r)
		}
	}()
	return New(s), nil
}

func orDefault(v, def int) int {
	if v > 0 {
		return v
	}
	return def
}

func splitList(values string) []string {
	if strings.TrimSpace(values) == "" {
		return nil
	}
	parts := strings.Split(values, ",")
	out := make([]string, len(parts))
	for i, part := range parts {
		out[i] = strings.TrimSpace(part)
	}
	return out
}

func parseDeclarations(values string) []declaration {
	if strings.TrimSpace(values) == "" {
		return nil
	}
	parts := strings.Split(values, ",")
	out := make([]declaration, len(parts))
	for i, part := range parts {
		out[i] = parseDeclaration(strings.TrimSpace(part))
	}
	return out
}

func (c *checker) run(pass *analysis.Pass) {
	varToDist, paramToDist, returnToDist, typeParamToDist := c.distances(pass)

	c.checkVariables(pass, varToDist)
	c.checkParams(pass, paramToDist)
	c.checkReturns(pass, returnToDist)
	c.checkTypeParams(pass, typeParamToDist)
}

func (c *checker) ignoredName(name string) bool {
	for _, n := range c.ignoreNames {
		if n == name {
			return true
		}
	}
	return false
}

func (c *checker) ignoredDecl(match func(declaration) bool) bool {
	for _, d := range c.ignoreDeclarations {
		if match(d) {
			return true
		}
	}
	return false
}

func (c *checker) checkVariables(pass *analysis.Pass, varToDist map[variable]int) {
	for _, vari := range inReportOrder(varToDist) {
		dist := varToDist[vari]
		if c.ignoredName(vari.name) {
			continue
		}

		if c.ignoredDecl(vari.match) {
			continue
		}

		if c.checkNameAndDistance(vari.name, dist) {
			continue
		}

		if c.checkTypeAssertOk(vari) {
			continue
		}

		if c.checkMapIndexOk(vari) {
			continue
		}

		if c.checkChannelReceiveOk(vari) {
			continue
		}

		if vari.isConventional() {
			continue
		}

		if vari.assign != nil {
			pass.Reportf(vari.assign.Pos(), "%s name '%s' is too short for the scope of its usage", vari.kindName(), vari.name)
			continue
		}

		pass.Reportf(vari.valueSpec.Pos(), "%s name '%s' is too short for the scope of its usage", vari.kindName(), vari.name)
	}
}

func (c *checker) checkParams(pass *analysis.Pass, paramToDist map[parameter]int) {
	for _, param := range inReportOrder(paramToDist) {
		dist := paramToDist[param]
		if c.ignoredName(param.name) {
			continue
		}

		if c.ignoredDecl(param.match) {
			continue
		}

		if c.checkNameAndDistance(param.name, dist) {
			continue
		}

		if param.isConventional() {
			continue
		}

		pass.Reportf(param.field.Pos(), "parameter name '%s' is too short for the scope of its usage", param.name)
	}
}

func (c *checker) checkReturns(pass *analysis.Pass, returnToDist map[parameter]int) {
	for _, returnValue := range inReportOrder(returnToDist) {
		dist := returnToDist[returnValue]
		if c.ignoredName(returnValue.name) {
			continue
		}

		if c.ignoredDecl(returnValue.match) {
			continue
		}

		if c.checkNameAndDistance(returnValue.name, dist) {
			continue
		}

		pass.Reportf(returnValue.field.Pos(), "return value name '%s' is too short for the scope of its usage", returnValue.name)
	}
}

func (c *checker) checkTypeParams(pass *analysis.Pass, paramToDist map[typeParam]int) {
	for _, param := range inReportOrder(paramToDist) {
		dist := paramToDist[param]
		if c.ignoredName(param.name) {
			continue
		}

		if c.ignoredDecl(param.match) {
			continue
		}

		if c.checkNameAndDistance(param.name, dist) {
			continue
		}

		pass.Reportf(param.field.Pos(), "type parameter name '%s' is too short for the scope of its usage", param.name)
	}
}

func (c *checker) checkNameAndDistance(name string, dist int) bool {
	if len(name) >= c.minNameLength {
		return true
	}

	if dist <= c.maxDistance {
		return true
	}

	return false
}

func (c *checker) checkTypeAssertOk(vari variable) bool {
	return c.ignoreTypeAssertOk && vari.isTypeAssertOk()
}

func (c *checker) checkMapIndexOk(vari variable) bool {
	return c.ignoreMapIndexOk && vari.isMapIndexOk()
}

func (c *checker) checkChannelReceiveOk(vari variable) bool {
	return c.ignoreChannelReceiveOk && vari.isChannelReceiveOk()
}

func (c *checker) distances(pass *analysis.Pass) (map[variable]int, map[parameter]int, map[parameter]int, map[typeParam]int) {
	assignIdents, valueSpecIdents, paramIdents, returnIdents, typeParamIdents, imports, switches := c.identsAndImports(pass)
	names := &namer{imports: imports, memo: map[types.Type]string{}}
	typeSwitchAssigns := make(map[ast.Stmt]bool, len(switches))
	for _, s := range switches {
		typeSwitchAssigns[s.Assign] = true
	}

	varToDist := map[variable]int{}

	for _, ident := range assignIdents {
		assign := ident.Obj.Decl.(*ast.AssignStmt)

		var typ string
		if typeSwitchAssigns[assign] {
			typ = "<type-switched>"
		} else {
			typ = names.short(pass.TypesInfo.TypeOf(ident))
		}

		vari := variable{
			name:   ident.Name,
			typ:    typ,
			assign: assign,
		}

		useLine := pass.Fset.Position(ident.NamePos).Line
		declLine := pass.Fset.Position(assign.Pos()).Line
		varToDist[vari] = useLine - declLine
	}

	for _, ident := range valueSpecIdents {
		valueSpec := ident.Obj.Decl.(*ast.ValueSpec)

		vari := variable{
			name:      ident.Name,
			constant:  ident.Obj.Kind == ast.Con,
			typ:       names.short(pass.TypesInfo.TypeOf(ident)),
			valueSpec: valueSpec,
		}

		useLine := pass.Fset.Position(ident.NamePos).Line
		declLine := pass.Fset.Position(valueSpec.Pos()).Line
		varToDist[vari] = useLine - declLine
	}

	paramToDist := map[parameter]int{}

	for _, ident := range paramIdents {
		field := ident.Obj.Decl.(*ast.Field)

		param := parameter{
			name:  ident.Name,
			typ:   names.short(pass.TypesInfo.TypeOf(field.Type)),
			field: field,
		}

		useLine := pass.Fset.Position(ident.NamePos).Line
		declLine := pass.Fset.Position(field.Pos()).Line
		paramToDist[param] = useLine - declLine
	}

	returnToDist := map[parameter]int{}

	for _, ident := range returnIdents {
		field := ident.Obj.Decl.(*ast.Field)

		param := parameter{
			name:  ident.Name,
			typ:   names.short(pass.TypesInfo.TypeOf(ident)),
			field: field,
		}

		useLine := pass.Fset.Position(ident.NamePos).Line
		declLine := pass.Fset.Position(field.Pos()).Line
		returnToDist[param] = useLine - declLine
	}

	typeParamToDist := map[typeParam]int{}

	for _, ident := range typeParamIdents {
		field := ident.Obj.Decl.(*ast.Field)

		param := typeParam{
			name:  ident.Name,
			typ:   names.short(pass.TypesInfo.TypeOf(field.Type)),
			field: field,
		}

		useLine := pass.Fset.Position(ident.NamePos).Line
		declLine := pass.Fset.Position(field.Pos()).Line
		typeParamToDist[param] = useLine - declLine
	}

	return varToDist, paramToDist, returnToDist, typeParamToDist
}

func (c *checker) identsAndImports(pass *analysis.Pass) ([]*ast.Ident, []*ast.Ident, []*ast.Ident, []*ast.Ident,
	[]*ast.Ident, []importDeclaration, []*ast.TypeSwitchStmt) {
	ins := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)

	filter := []ast.Node{
		(*ast.ImportSpec)(nil),
		(*ast.FuncDecl)(nil),
		(*ast.FuncLit)(nil),
		(*ast.CompositeLit)(nil),
		(*ast.TypeSwitchStmt)(nil),
		(*ast.Ident)(nil),
	}

	assignIdents := []*ast.Ident{}
	valueSpecIdents := []*ast.Ident{}
	paramIdents := []*ast.Ident{}
	returnIdents := []*ast.Ident{}
	typeParamIdents := []*ast.Ident{}
	imports := []importDeclaration{}
	switches := []*ast.TypeSwitchStmt{}

	kinds := map[*ast.Field]fieldKind{}
	compositeKeys := map[ast.Expr]bool{}

	ins.Preorder(filter, func(node ast.Node) {
		switch node2 := node.(type) {
		case *ast.ImportSpec:
			decl, ok := importSpecToDecl(node2, pass.Pkg.Imports())
			if !ok {
				return
			}

			imports = append(imports, decl)

		case *ast.FuncDecl:
			if node2.Recv != nil {
				mark(kinds, node2.Recv, kindReceiver)
			}
			mark(kinds, node2.Type.Results, kindReturn)
			mark(kinds, node2.Type.TypeParams, kindTypeParam)
			mark(kinds, node2.Type.Params, kindParam)

		case *ast.FuncLit:
			mark(kinds, node2.Type.Results, kindReturn)
			mark(kinds, node2.Type.Params, kindParam)

		case *ast.CompositeLit:
			if _, ok := node2.Type.(*ast.MapType); ok {
				return
			}
			for _, elt := range node2.Elts {
				if kv, ok := elt.(*ast.KeyValueExpr); ok {
					compositeKeys[kv.Key] = true
				}
			}

		case *ast.TypeSwitchStmt:
			switches = append(switches, node2)

		case *ast.Ident:
			if node2.Obj == nil {
				return
			}

			if compositeKeys[node2] {
				return
			}

			switch objDecl := node2.Obj.Decl.(type) {
			case *ast.AssignStmt:
				assignIdents = append(assignIdents, node2)

			case *ast.ValueSpec:
				valueSpecIdents = append(valueSpecIdents, node2)

			case *ast.Field:
				switch kinds[objDecl] {
				case kindReceiver:
					if !c.checkReceiver {
						return
					}

					paramIdents = append(paramIdents, node2)

				case kindReturn:
					if !c.checkReturn {
						return
					}

					returnIdents = append(returnIdents, node2)

				case kindTypeParam:
					if !c.checkTypeParameters {
						return
					}

					typeParamIdents = append(typeParamIdents, node2)

				case kindParam:
					paramIdents = append(paramIdents, node2)
				}
			}
		}
	})

	imports = append(imports, importDeclaration{
		path: pass.Pkg.Path(),
		self: true,
	})

	sort.Slice(imports, func(a, b int) bool {
		return len(imports[a].path) > len(imports[b].path)
	})

	return assignIdents, valueSpecIdents, paramIdents, returnIdents, typeParamIdents, imports, switches
}

func mark(kinds map[*ast.Field]fieldKind, list *ast.FieldList, kind fieldKind) {
	if list == nil {
		return
	}
	for _, f := range list.List {
		if _, ok := kinds[f]; !ok {
			kinds[f] = kind
		}
	}
}

func importSpecToDecl(spec *ast.ImportSpec, imports []*types.Package) (importDeclaration, bool) {
	path := strings.TrimSuffix(strings.TrimPrefix(spec.Path.Value, "\""), "\"")

	if spec.Name != nil {
		return importDeclaration{
			name: spec.Name.Name,
			path: path,
		}, true
	}

	for _, imp := range imports {
		if imp.Path() == path {
			return importDeclaration{
				name: imp.Name(),
				path: path,
			}, true
		}
	}

	return importDeclaration{}, false
}

func (v variable) isTypeAssertOk() bool {
	if v.name != "ok" {
		return false
	}

	if v.assign == nil {
		return false
	}

	if len(v.assign.Lhs) != 2 {
		return false
	}

	ident, ok := v.assign.Lhs[1].(*ast.Ident)
	if !ok {
		return false
	}

	if ident.Name != "ok" {
		return false
	}

	if len(v.assign.Rhs) != 1 {
		return false
	}

	if _, ok := v.assign.Rhs[0].(*ast.TypeAssertExpr); !ok {
		return false
	}

	return true
}

func (v variable) isMapIndexOk() bool {
	if v.name != "ok" {
		return false
	}

	if v.assign == nil {
		return false
	}

	if len(v.assign.Lhs) != 2 {
		return false
	}

	ident, ok := v.assign.Lhs[1].(*ast.Ident)
	if !ok {
		return false
	}

	if ident.Name != "ok" {
		return false
	}

	if len(v.assign.Rhs) != 1 {
		return false
	}

	if _, ok := v.assign.Rhs[0].(*ast.IndexExpr); !ok {
		return false
	}

	return true
}

func (v variable) isChannelReceiveOk() bool {
	if v.name != "ok" {
		return false
	}

	if v.assign == nil {
		return false
	}

	if len(v.assign.Lhs) != 2 {
		return false
	}

	ident, ok := v.assign.Lhs[1].(*ast.Ident)
	if !ok {
		return false
	}

	if ident.Name != "ok" {
		return false
	}

	if len(v.assign.Rhs) != 1 {
		return false
	}

	unary, ok := v.assign.Rhs[0].(*ast.UnaryExpr)
	if !ok {
		return false
	}

	if unary.Op != token.ARROW {
		return false
	}

	return true
}

func (v variable) isConventional() bool {
	for _, decl := range conventionalDecls {
		if v.match(decl) {
			return true
		}
	}

	return false
}

func (v variable) match(decl declaration) bool {
	if v.name != decl.name {
		return false
	}

	if v.constant != decl.constant {
		return false
	}

	if v.constant {
		return true
	}

	if v.typ == "" {
		return false
	}

	return decl.typ == v.typ
}

func (v variable) kindName() string {
	if v.constant {
		return "constant"
	}

	return "variable"
}

func (p parameter) isConventional() bool {
	for _, decl := range conventionalDecls {
		if p.match(decl) {
			return true
		}
	}

	return false
}

func (p parameter) match(decl declaration) bool {
	return p.name == decl.name && decl.typ == p.typ
}

func (p typeParam) match(decl declaration) bool {
	return p.name == decl.name && decl.typ == p.typ
}

func parseDeclaration(decl string) declaration {
	if strings.HasPrefix(decl, "const ") {
		return declaration{
			name:     strings.TrimPrefix(decl, "const "),
			constant: true,
		}
	}

	parts := strings.SplitN(decl, " ", 2)

	return declaration{
		name: parts[0],
		typ:  parts[1],
	}
}

type namer struct {
	imports []importDeclaration
	memo    map[types.Type]string
}

func (n *namer) short(typ types.Type) string {
	if typ == nil {
		return ""
	}

	if s, ok := n.memo[typ]; ok {
		return s
	}

	typStr := typ.String()

	for _, imp := range n.imports {
		prefix := imp.path + "."

		replace := ""
		if !imp.self {
			replace = imp.name + "."
		}

		typStr = strings.ReplaceAll(typStr, prefix, replace)
	}

	n.memo[typ] = typStr
	return typStr
}

type reportKey interface {
	comparable
	at() (token.Pos, string)
}

func (v variable) at() (token.Pos, string) {
	if v.assign != nil {
		return v.assign.Pos(), v.name
	}
	return v.valueSpec.Pos(), v.name
}

func (p parameter) at() (token.Pos, string) { return p.field.Pos(), p.name }

func (p typeParam) at() (token.Pos, string) { return p.field.Pos(), p.name }

func inReportOrder[K reportKey](m map[K]int) []K {
	keys := make([]K, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.SortFunc(keys, func(a, b K) int {
		pa, na := a.at()
		pb, nb := b.at()
		if c := cmp.Compare(pa, pb); c != 0 {
			return c
		}
		return strings.Compare(nb, na)
	})
	return keys
}
