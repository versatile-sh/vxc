// Package arangolint is vxc's native port of the arangolint linter (MIT, Gabriel Augendre), with the same findings.
package arangolint

import (
	"errors"
	"go/ast"
	"go/token"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
)

const (
	allowImplicitFieldName      = "AllowImplicit"
	msgMissingAllowImplicit     = "missing AllowImplicit option"
	msgQueryConcatenation       = "query string uses concatenation instead of bind variables"
	methodBeginTransaction      = "BeginTransaction"
	methodQuery                 = "Query"
	methodQueryBatch            = "QueryBatch"
	methodValidateQuery         = "ValidateQuery"
	methodExplainQuery          = "ExplainQuery"
	expectedBeginTxnArgs        = 3
	arangoDatabaseTypeSuffix    = "github.com/arangodb/go-driver/v2/arangodb.Database"
	arangoTransactionTypeSuffix = "github.com/arangodb/go-driver/v2/arangodb.Transaction"
	arangoPackageSuffix         = "github.com/arangodb/go-driver/v2/arangodb"
	fmtPackagePath              = "fmt"
)

var errInvalidAnalysis = errors.New("invalid analysis")

// Analyzer is arangolint with its default settings.
var Analyzer = &analysis.Analyzer{
	Name:     "arangolint",
	Doc:      "opinionated best practices for arangodb client",
	Run:      run,
	Requires: []*analysis.Analyzer{inspect.Analyzer},
}

func run(pass *analysis.Pass) (interface{}, error) {
	inspctr, typeValid := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	if !typeValid {
		return nil, errInvalidAnalysis
	}

	nodeFilter := []ast.Node{(*ast.CallExpr)(nil)}
	inspctr.WithStack(nodeFilter, func(node ast.Node, push bool, stack []ast.Node) (proceed bool) {
		if !push {
			return true
		}

		call := node.(*ast.CallExpr)
		handleBeginTransactionCall(call, pass, stack)
		handleQueryCall(call, pass, stack)

		return true
	})

	return nil, nil
}

func handleBeginTransactionCall(call *ast.CallExpr, pass *analysis.Pass, stack []ast.Node) {
	if !isBeginTransaction(call, pass) {
		return
	}

	diag := analysis.Diagnostic{
		Pos:     call.Args[2].Pos(),
		Message: msgMissingAllowImplicit,
	}

	arg := unwrapParens(call.Args[2])

	if shouldReportMissingAllowImplicit(arg, pass, stack, call.Pos()) {
		pass.Report(diag)
	}
}

func handleQueryCall(call *ast.CallExpr, pass *analysis.Pass, stack []ast.Node) {
	methodName, queryArgIndex := identifyQueryMethod(call, pass)
	if methodName == "" {
		return
	}

	if len(call.Args) <= queryArgIndex {
		return
	}

	queryArg := unwrapParens(call.Args[queryArgIndex])

	if shouldReportQueryConcatenation(queryArg, pass, stack, call.Pos()) {
		diag := analysis.Diagnostic{
			Pos:     queryArg.Pos(),
			Message: msgQueryConcatenation,
		}
		pass.Report(diag)
	}
}

func identifyQueryMethod(
	call *ast.CallExpr,
	pass *analysis.Pass,
) (methodName string, queryArgIndex int) {
	selExpr, isSelector := call.Fun.(*ast.SelectorExpr)
	if !isSelector || selExpr.Sel == nil {
		return "", 0
	}

	methodName = selExpr.Sel.Name

	queryArgIndex = getQueryArgIndex(methodName)
	if queryArgIndex == -1 {
		return "", 0
	}

	xType := pass.TypesInfo.TypeOf(selExpr.X)
	if xType == nil {
		return "", 0
	}

	if isQueryReceiverType(xType, pass) {
		return methodName, queryArgIndex
	}

	return "", 0
}

func getQueryArgIndex(methodName string) int {
	switch methodName {
	case methodQuery, methodQueryBatch, methodValidateQuery, methodExplainQuery:
		return 1
	default:
		return -1
	}
}

func isQueryReceiverType(xType types.Type, pass *analysis.Pass) bool {

	dbType, trxType := getArangoDBTypes(pass)

	if dbType != nil && types.AssignableTo(xType, dbType) {
		return true
	}

	if trxType != nil && types.AssignableTo(xType, trxType) {
		return true
	}

	receiverTypeStr := xType.String()

	return strings.HasSuffix(receiverTypeStr, arangoDatabaseTypeSuffix) ||
		strings.HasSuffix(receiverTypeStr, arangoTransactionTypeSuffix)
}

func getArangoDBTypes(pass *analysis.Pass) (dbType, trxType types.Type) {
	for _, imp := range pass.Pkg.Imports() {
		if !strings.HasSuffix(imp.Path(), arangoPackageSuffix) {
			continue
		}

		dbType = lookupType(imp, "Database")
		trxType = lookupType(imp, "Transaction")

		break
	}

	return dbType, trxType
}

func lookupType(pkg *types.Package, name string) types.Type {
	obj := pkg.Scope().Lookup(name)
	if obj == nil {
		return nil
	}

	tn, typeOK := obj.(*types.TypeName)
	if !typeOK {
		return nil
	}

	return tn.Type()
}

func shouldReportMissingAllowImplicit(
	arg ast.Expr,
	pass *analysis.Pass,
	stack []ast.Node,
	callPos token.Pos,
) bool {
	switch optsExpr := arg.(type) {
	case *ast.Ident:

		if isNilIdent(optsExpr) {
			return true
		}

		return !hasAllowImplicitForIdent(optsExpr, pass, stack, callPos)

	case *ast.UnaryExpr:

		if has, ok := compositeAllowsImplicit(optsExpr); ok {
			return !has
		}

		if id, ok := optsExpr.X.(*ast.Ident); ok {
			return !hasAllowImplicitForIdent(id, pass, stack, callPos)
		}

		if idx, ok := optsExpr.X.(*ast.IndexExpr); ok {
			return !hasAllowImplicitForIndex(idx, pass, stack, callPos)
		}

		return false

	case *ast.SelectorExpr:

		return !hasAllowImplicitForSelector(optsExpr, pass, stack, callPos)

	case *ast.IndexExpr:

		return !hasAllowImplicitForIndex(optsExpr, pass, stack, callPos)

	case *ast.CallExpr:

		if isTypeConversionToTxnOptionsPtrNil(optsExpr, pass) {
			return true
		}

		return false
	}

	return false
}

func unwrapParens(arg ast.Expr) ast.Expr {
	for {
		switch pe := arg.(type) {
		case *ast.ParenExpr:
			arg = pe.X
		default:
			return arg
		}
	}
}

func isNilIdent(e ast.Expr) bool {
	id, ok := e.(*ast.Ident)

	return ok && id.Name == "nil"
}

func isAllowImplicitSelector(s *ast.SelectorExpr) bool {
	return s != nil && s.Sel != nil && s.Sel.Name == allowImplicitFieldName
}

func shouldReportQueryConcatenation(
	arg ast.Expr,
	pass *analysis.Pass,
	stack []ast.Node,
	callPos token.Pos,
) bool {

	if isConcatenatedString(arg) {
		return true
	}

	if isFmtSprintfCall(arg, pass) {
		return true
	}

	if ident, ok := arg.(*ast.Ident); ok {
		return wasBuiltWithConcatenation(ident, pass, stack, callPos)
	}

	return false
}

func isConcatenatedString(expr ast.Expr) bool {
	expr = unwrapParens(expr)

	binExpr, ok := expr.(*ast.BinaryExpr)
	if !ok {
		return false
	}

	if binExpr.Op != token.ADD {
		return false
	}

	leftIsAllLiteral := isAllStringLiterals(binExpr.X)
	rightIsAllLiteral := isAllStringLiterals(binExpr.Y)

	if leftIsAllLiteral && rightIsAllLiteral {
		return false
	}

	return true
}

func isAllStringLiterals(expr ast.Expr) bool {
	expr = unwrapParens(expr)

	if isStringLiteral(expr) {
		return true
	}

	if binExpr, ok := expr.(*ast.BinaryExpr); ok && binExpr.Op == token.ADD {
		return isAllStringLiterals(binExpr.X) && isAllStringLiterals(binExpr.Y)
	}

	return false
}

func isStringLiteral(expr ast.Expr) bool {
	expr = unwrapParens(expr)
	lit, ok := expr.(*ast.BasicLit)

	return ok && lit.Kind == token.STRING
}

func isFmtSprintfCall(expr ast.Expr, pass *analysis.Pass) bool {
	expr = unwrapParens(expr)

	call, isCallExpr := expr.(*ast.CallExpr)
	if !isCallExpr {
		return false
	}

	selExpr, isSelectorExpr := call.Fun.(*ast.SelectorExpr)
	if !isSelectorExpr {
		return false
	}

	methodName := selExpr.Sel.Name
	if methodName != "Sprintf" {
		return false
	}

	if ident, isIdent := selExpr.X.(*ast.Ident); isIdent {
		if obj := pass.TypesInfo.ObjectOf(ident); obj != nil {
			if pkgName, isPkgName := obj.(*types.PkgName); isPkgName {
				return pkgName.Imported().Path() == fmtPackagePath
			}
		}
	}

	return false
}

func wasBuiltWithConcatenation(
	id *ast.Ident,
	pass *analysis.Pass,
	stack []ast.Node,
	callPos token.Pos,
) bool {
	obj := pass.TypesInfo.ObjectOf(id)
	if obj == nil {
		return false
	}

	blocks := ancestorBlocks(stack)

	found := scanPriorStatements(blocks, callPos, func(stmt ast.Stmt) bool {
		return stmtAssignsConcatenation(stmt, obj, pass)
	})

	if found {
		return true
	}

	return packageVarHasConcatenation(pass, obj)
}

func stmtAssignsConcatenation(stmt ast.Stmt, obj types.Object, pass *analysis.Pass) bool {

	if assign, isAssign := stmt.(*ast.AssignStmt); isAssign {
		return assignStmtAssignsConcatenation(assign, obj, pass)
	}

	if declStmt, isDeclStmt := stmt.(*ast.DeclStmt); isDeclStmt {
		return declStmtAssignsConcatenation(declStmt, obj, pass)
	}

	switch stmtTyped := stmt.(type) {
	case *ast.IfStmt:
		return ifStmtAssignsConcatenation(stmtTyped, obj, pass)
	case *ast.ForStmt:
		return forStmtAssignsConcatenation(stmtTyped, obj, pass)
	case *ast.RangeStmt:
		return rangeStmtAssignsConcatenation(stmtTyped, obj, pass)
	case *ast.SwitchStmt:
		return switchStmtAssignsConcatenation(stmtTyped, obj, pass)
	}

	return false
}

func assignStmtAssignsConcatenation(
	assign *ast.AssignStmt,
	obj types.Object,
	pass *analysis.Pass,
) bool {
	for lhsIndex, lhs := range assign.Lhs {
		lhsIdent, isIdent := lhs.(*ast.Ident)
		if !isIdent {
			continue
		}

		if pass.TypesInfo.ObjectOf(lhsIdent) != obj {
			continue
		}

		rhs := getRHSForLHS(assign, lhsIndex)
		if rhs == nil {
			continue
		}

		if isConcatenatedString(rhs) || isFmtSprintfCall(rhs, pass) {
			return true
		}

		if assign.Tok == token.ADD_ASSIGN {

			if !isStringLiteral(rhs) {
				return true
			}
		}
	}

	return false
}

func getRHSForLHS(assign *ast.AssignStmt, lhsIndex int) ast.Expr {
	switch {
	case len(assign.Rhs) == len(assign.Lhs):
		return assign.Rhs[lhsIndex]
	case len(assign.Rhs) == 1:
		return assign.Rhs[0]
	default:
		return nil
	}
}

func declStmtAssignsConcatenation(
	declStmt *ast.DeclStmt,
	obj types.Object,
	pass *analysis.Pass,
) bool {
	genDecl, isGenDecl := declStmt.Decl.(*ast.GenDecl)
	if !isGenDecl || genDecl.Tok != token.VAR {
		return false
	}

	for _, spec := range genDecl.Specs {
		valueSpec, isValueSpec := spec.(*ast.ValueSpec)
		if !isValueSpec {
			continue
		}

		if varDeclHasConcatenation(valueSpec, obj, pass) {
			return true
		}
	}

	return false
}

func varDeclHasConcatenation(valueSpec *ast.ValueSpec, obj types.Object, pass *analysis.Pass) bool {
	targetIndex := -1

	for nameIndex, name := range valueSpec.Names {
		if pass.TypesInfo.ObjectOf(name) == obj {
			targetIndex = nameIndex

			break
		}
	}

	if targetIndex == -1 {
		return false
	}

	rhsValue := getRHSValueForIndex(valueSpec, targetIndex)
	if rhsValue == nil {
		return false
	}

	return isConcatenatedString(rhsValue) || isFmtSprintfCall(rhsValue, pass)
}

func getRHSValueForIndex(valueSpec *ast.ValueSpec, targetIndex int) ast.Expr {
	switch {
	case targetIndex < len(valueSpec.Values):
		return valueSpec.Values[targetIndex]
	case len(valueSpec.Values) == 1:
		return valueSpec.Values[0]
	default:
		return nil
	}
}

func packageVarHasConcatenation(pass *analysis.Pass, obj types.Object) bool {
	for _, f := range pass.Files {
		for _, decl := range f.Decls {
			genDecl, ok := decl.(*ast.GenDecl)
			if !ok || genDecl.Tok != token.VAR {
				continue
			}

			for _, spec := range genDecl.Specs {
				valueSpec, ok := spec.(*ast.ValueSpec)
				if !ok {
					continue
				}

				if varDeclHasConcatenation(valueSpec, obj, pass) {
					return true
				}
			}
		}
	}

	return false
}

func ifStmtAssignsConcatenation(stmt *ast.IfStmt, obj types.Object, pass *analysis.Pass) bool {
	for _, s := range stmt.Body.List {
		if stmtAssignsConcatenation(s, obj, pass) {
			return true
		}
	}

	if stmt.Else != nil {
		switch elseNode := stmt.Else.(type) {
		case *ast.BlockStmt:
			for _, s := range elseNode.List {
				if stmtAssignsConcatenation(s, obj, pass) {
					return true
				}
			}
		case *ast.IfStmt:
			if stmtAssignsConcatenation(elseNode, obj, pass) {
				return true
			}
		}
	}

	return false
}

func forStmtAssignsConcatenation(stmt *ast.ForStmt, obj types.Object, pass *analysis.Pass) bool {
	if assign, ok := stmt.Init.(*ast.AssignStmt); ok {
		if stmtAssignsConcatenation(assign, obj, pass) {
			return true
		}
	}

	for _, s := range stmt.Body.List {
		if stmtAssignsConcatenation(s, obj, pass) {
			return true
		}
	}

	return false
}

func rangeStmtAssignsConcatenation(
	stmt *ast.RangeStmt,
	obj types.Object,
	pass *analysis.Pass,
) bool {
	if stmt == nil || stmt.Body == nil {
		return false
	}

	for _, s := range stmt.Body.List {
		if stmtAssignsConcatenation(s, obj, pass) {
			return true
		}
	}

	return false
}

func switchStmtAssignsConcatenation(
	stmt *ast.SwitchStmt,
	obj types.Object,
	pass *analysis.Pass,
) bool {
	if assign, ok := stmt.Init.(*ast.AssignStmt); ok {
		if stmtAssignsConcatenation(assign, obj, pass) {
			return true
		}
	}

	for _, cc := range stmt.Body.List {
		if clause, ok := cc.(*ast.CaseClause); ok {
			for _, s := range clause.Body {
				if stmtAssignsConcatenation(s, obj, pass) {
					return true
				}
			}
		}
	}

	return false
}

func isBeginTransaction(call *ast.CallExpr, pass *analysis.Pass) bool {
	selExpr, isSelector := call.Fun.(*ast.SelectorExpr)
	if !isSelector {
		return false
	}

	if selExpr.Sel == nil || selExpr.Sel.Name != methodBeginTransaction {
		return false
	}

	if len(call.Args) != expectedBeginTxnArgs {
		return false
	}

	xType := pass.TypesInfo.TypeOf(selExpr.X)
	if xType == nil {
		return false
	}

	var dbType types.Type

	for _, imp := range pass.Pkg.Imports() {
		if strings.HasSuffix(imp.Path(), arangoPackageSuffix) {
			if obj := imp.Scope().Lookup("Database"); obj != nil {
				if tn, ok := obj.(*types.TypeName); ok {
					dbType = tn.Type()
				}
			}

			break
		}
	}

	if dbType != nil {

		if types.AssignableTo(xType, dbType) {
			return true
		}
	}

	return strings.HasSuffix(xType.String(), arangoDatabaseTypeSuffix)
}

func hasAllowImplicitForSelector(
	sel *ast.SelectorExpr,
	pass *analysis.Pass,
	stack []ast.Node,
	callPos token.Pos,
) bool {

	if innerIdx, ok := sel.X.(*ast.IndexExpr); ok {
		blocks := ancestorBlocks(stack)

		return scanPriorStatements(blocks, callPos, func(stmt ast.Stmt) bool {
			return setsAllowImplicitForIndex(stmt, innerIdx, pass)
		})
	}

	root := rootIdent(sel)

	if root == nil {
		if innerIdx, ok := sel.X.(*ast.IndexExpr); ok {
			root = rootIdent(innerIdx.X)
		}
	}

	if root == nil {
		return false
	}

	rootObj := pass.TypesInfo.ObjectOf(root)
	if rootObj == nil {
		return false
	}

	blocks := ancestorBlocks(stack)

	return scanPriorStatements(blocks, callPos, func(stmt ast.Stmt) bool {
		return setsAllowImplicitForObjectInAssign(stmt, rootObj, pass)
	})
}

func setsAllowImplicitForObjectInAssign(stmt ast.Stmt, obj types.Object, pass *analysis.Pass) bool {
	assign, ok := stmt.(*ast.AssignStmt)
	if !ok {
		return false
	}

	for _, lhs := range assign.Lhs {
		sel, ok := lhs.(*ast.SelectorExpr)
		if !ok {
			continue
		}

		if !isAllowImplicitSelector(sel) {
			continue
		}

		if r := rootIdent(sel.X); r != nil {
			if pass.TypesInfo.ObjectOf(r) == obj {
				return true
			}

			continue
		}

		if idx, ok := sel.X.(*ast.IndexExpr); ok {
			if root := rootIdent(idx.X); root != nil && pass.TypesInfo.ObjectOf(root) == obj {
				return true
			}
		}

		if innerSel, ok := sel.X.(*ast.SelectorExpr); ok {
			if idx, ok := innerSel.X.(*ast.IndexExpr); ok {
				if root := rootIdent(idx.X); root != nil && pass.TypesInfo.ObjectOf(root) == obj {
					return true
				}
			}
		}
	}

	return false
}

func hasAllowImplicitForIdent(
	id *ast.Ident,
	pass *analysis.Pass,
	stack []ast.Node,
	callPos token.Pos,
) bool {
	obj := pass.TypesInfo.ObjectOf(id)
	if obj == nil {
		return false
	}

	blocks := ancestorBlocks(stack)

	if scanPriorStatements(blocks, callPos, func(stmt ast.Stmt) bool {
		return stmtSetsAllowImplicitForObj(stmt, obj, pass)
	}) {
		return true
	}

	if hasAllowImplicitForPackageVar(pass, obj) {
		return true
	}

	return false
}

func ancestorBlocks(stack []ast.Node) []*ast.BlockStmt {
	var blks []*ast.BlockStmt
	for i := len(stack) - 1; i >= 0; i-- {
		if blk, ok := stack[i].(*ast.BlockStmt); ok {
			blks = append(blks, blk)
		}
	}

	return blks
}

func scanPriorStatements(blocks []*ast.BlockStmt, until token.Pos, visit func(ast.Stmt) bool) bool {
	for _, blk := range blocks {
		for _, stmt := range blk.List {
			if stmt == nil {
				continue
			}

			if stmt.Pos() >= until {
				break
			}

			if visit(stmt) {
				return true
			}
		}
	}

	return false
}

func initHasAllowImplicitForObj(
	assign *ast.AssignStmt,
	obj types.Object,
	pass *analysis.Pass,
) bool {

	for lhsIndex, lhs := range assign.Lhs {
		id, ok := lhs.(*ast.Ident)
		if !ok {
			continue
		}

		if pass.TypesInfo.ObjectOf(id) != obj {
			continue
		}

		var rhsValue ast.Expr

		switch {
		case len(assign.Rhs) == len(assign.Lhs):
			rhsValue = assign.Rhs[lhsIndex]
		case len(assign.Rhs) == 1:
			rhsValue = assign.Rhs[0]
		default:
			continue
		}

		if has, ok := compositeAllowsImplicit(rhsValue); ok {
			return has
		}
	}

	return false
}

func declInitHasAllowImplicitForObj(stmt ast.Stmt, obj types.Object, pass *analysis.Pass) bool {
	declStmt, isDeclStmt := stmt.(*ast.DeclStmt)
	if !isDeclStmt {
		return false
	}

	genDecl, isGenDecl := declStmt.Decl.(*ast.GenDecl)
	if !isGenDecl || genDecl.Tok != token.VAR {
		return false
	}

	for _, spec := range genDecl.Specs {
		valueSpec, isValueSpec := spec.(*ast.ValueSpec)
		if !isValueSpec {
			continue
		}

		if valueSpecHasAllowImplicitForObj(valueSpec, obj, pass) {
			return true
		}
	}

	return false
}

func valueSpecHasAllowImplicitForObj(
	valueSpec *ast.ValueSpec,
	obj types.Object,
	pass *analysis.Pass,
) bool {

	targetIndex := -1

	for i, name := range valueSpec.Names {
		if pass.TypesInfo.ObjectOf(name) == obj {
			targetIndex = i

			break
		}
	}

	if targetIndex == -1 {
		return false
	}

	var rhsValue ast.Expr

	switch {
	case targetIndex < len(valueSpec.Values):
		rhsValue = valueSpec.Values[targetIndex]
	case len(valueSpec.Values) == 1:
		rhsValue = valueSpec.Values[0]
	default:
		return false
	}

	if has, ok := compositeAllowsImplicit(rhsValue); ok {
		return has
	}

	return false
}

func stmtSetsAllowImplicitForObj(stmt ast.Stmt, obj types.Object, pass *analysis.Pass) bool {

	if setsAllowImplicitForObjectInAssign(stmt, obj, pass) {
		return true
	}

	if assign, ok := stmt.(*ast.AssignStmt); ok {
		if initHasAllowImplicitForObj(assign, obj, pass) {
			return true
		}
	}

	if declInitHasAllowImplicitForObj(stmt, obj, pass) {
		return true
	}

	switch stmtNode := stmt.(type) {
	case *ast.IfStmt:
		if handleIfAllowImplicit(stmtNode, obj, pass) {
			return true
		}
	case *ast.ForStmt:
		if handleForAllowImplicit(stmtNode, obj, pass) {
			return true
		}
	case *ast.RangeStmt:
		if handleRangeAllowImplicit(stmtNode, obj, pass) {
			return true
		}
	case *ast.SwitchStmt:
		if handleSwitchAllowImplicit(stmtNode, obj, pass) {
			return true
		}
	}

	return false
}

func rootIdent(expr ast.Expr) *ast.Ident {
	for {
		switch typedExpr := expr.(type) {
		case *ast.Ident:
			return typedExpr
		case *ast.ParenExpr:
			expr = typedExpr.X
		case *ast.StarExpr:
			expr = typedExpr.X
		case *ast.SelectorExpr:
			expr = typedExpr.X
		case *ast.IndexExpr:
			expr = typedExpr.X
		case *ast.SliceExpr:
			expr = typedExpr.X
		default:
			return nil
		}
	}
}

func isTypeConversionToTxnOptionsPtrNil(call *ast.CallExpr, pass *analysis.Pass) bool {

	if len(call.Args) != 1 {
		return false
	}

	if !isNilIdent(call.Args[0]) {
		return false
	}

	if t := pass.TypesInfo.TypeOf(call.Fun); t != nil {
		if _, ok := t.(*types.Pointer); ok {
			return true
		}
	}

	fun := call.Fun
	for {
		if p, ok := fun.(*ast.ParenExpr); ok {
			fun = p.X

			continue
		}

		break
	}

	_, ok := fun.(*ast.StarExpr)

	return ok
}

func hasAllowImplicitForPackageVar(pass *analysis.Pass, obj types.Object) bool {

	for _, f := range pass.Files {
		for _, decl := range f.Decls {
			genDecl, ok := decl.(*ast.GenDecl)
			if !ok || genDecl.Tok != token.VAR {
				continue
			}

			for _, spec := range genDecl.Specs {
				valueSpec, ok := spec.(*ast.ValueSpec)
				if !ok {
					continue
				}

				if valueSpecHasAllowImplicitForObj(valueSpec, obj, pass) {
					return true
				}
			}
		}
	}

	return false
}

func compositeAllowsImplicit(expr ast.Expr) (bool, bool) {
	expr = unwrapParens(expr)

	if ue, ok := expr.(*ast.UnaryExpr); ok {
		expr = unwrapParens(ue.X)
	}

	if cl, ok := expr.(*ast.CompositeLit); ok {
		for _, elt := range cl.Elts {
			if kv, ok := elt.(*ast.KeyValueExpr); ok {
				if ident, ok := kv.Key.(*ast.Ident); ok && ident.Name == allowImplicitFieldName {
					return true, true
				}
			}
		}

		return false, true
	}

	return false, false
}

func handleIfAllowImplicit(stmtNode *ast.IfStmt, obj types.Object, pass *analysis.Pass) bool {

	for _, st := range stmtNode.Body.List {
		if stmtSetsAllowImplicitForObj(st, obj, pass) {
			return true
		}
	}

	switch elseNode := stmtNode.Else.(type) {
	case *ast.BlockStmt:
		for _, st := range elseNode.List {
			if stmtSetsAllowImplicitForObj(st, obj, pass) {
				return true
			}
		}
	case *ast.IfStmt:
		if stmtSetsAllowImplicitForObj(elseNode, obj, pass) {
			return true
		}
	}

	return false
}

func handleForAllowImplicit(stmtNode *ast.ForStmt, obj types.Object, pass *analysis.Pass) bool {

	if assign, ok := stmtNode.Init.(*ast.AssignStmt); ok {
		if initHasAllowImplicitForObj(assign, obj, pass) {
			return true
		}
	}

	for _, st := range stmtNode.Body.List {
		if stmtSetsAllowImplicitForObj(st, obj, pass) {
			return true
		}
	}

	return false
}

func handleSwitchAllowImplicit(
	stmtNode *ast.SwitchStmt,
	obj types.Object,
	pass *analysis.Pass,
) bool {
	if assign, ok := stmtNode.Init.(*ast.AssignStmt); ok {
		if initHasAllowImplicitForObj(assign, obj, pass) {
			return true
		}
	}

	for _, cc := range stmtNode.Body.List {
		if clause, ok := cc.(*ast.CaseClause); ok {
			for _, st := range clause.Body {
				if stmtSetsAllowImplicitForObj(st, obj, pass) {
					return true
				}
			}
		}
	}

	return false
}

func handleRangeAllowImplicit(stmtNode *ast.RangeStmt, obj types.Object, pass *analysis.Pass) bool {
	if stmtNode == nil || stmtNode.Body == nil {
		return false
	}

	for _, st := range stmtNode.Body.List {
		if stmtSetsAllowImplicitForObj(st, obj, pass) {
			return true
		}
	}

	return false
}

func hasAllowImplicitForIndex(
	idx *ast.IndexExpr,
	pass *analysis.Pass,
	stack []ast.Node,
	callPos token.Pos,
) bool {
	if idx == nil {
		return false
	}

	blocks := ancestorBlocks(stack)

	return scanPriorStatements(blocks, callPos, func(stmt ast.Stmt) bool {
		return setsAllowImplicitForIndex(stmt, idx, pass)
	})
}

func sameIndex(a, exprB ast.Expr) bool {
	a = unwrapParens(a)
	exprB = unwrapParens(exprB)

	litA, oka := a.(*ast.BasicLit)

	litB, okb := exprB.(*ast.BasicLit)
	if !oka || !okb {
		return false
	}

	if litA.Kind != token.INT || litB.Kind != token.INT {
		return false
	}

	return litA.Value == litB.Value
}

func sameIndexBase(idxA, idxB *ast.IndexExpr, pass *analysis.Pass) bool {
	baseA := rootIdent(idxA.X)
	baseB := rootIdent(idxB.X)

	if baseA == nil || baseB == nil {
		return false
	}

	if pass.TypesInfo.ObjectOf(baseA) != pass.TypesInfo.ObjectOf(baseB) {
		return false
	}

	return sameIndex(idxA.Index, idxB.Index)
}

func setsAllowImplicitForIndex(stmt ast.Stmt, target *ast.IndexExpr, pass *analysis.Pass) bool {
	assign, ok := stmt.(*ast.AssignStmt)
	if !ok {
		return false
	}

	for _, lhs := range assign.Lhs {
		sel, ok := lhs.(*ast.SelectorExpr)
		if !ok {
			continue
		}

		if !isAllowImplicitSelector(sel) {
			continue
		}

		if idx, ok := sel.X.(*ast.IndexExpr); ok {
			if sameIndexBase(idx, target, pass) {
				return true
			}
		}

		if innerSel, ok := sel.X.(*ast.SelectorExpr); ok {
			if idx, ok := innerSel.X.(*ast.IndexExpr); ok {
				if sameIndexBase(idx, target, pass) {
					return true
				}
			}
		}
	}

	return false
}
