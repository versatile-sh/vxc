package wslv5

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/format"
	"go/token"
	"go/types"
	"math"
	"slices"

	"golang.org/x/tools/go/analysis"
)

const (
	messageMissingWhitespaceAbove = "missing whitespace above this line"
	messageMissingWhitespaceBelow = "missing whitespace below this line"
	messageRemoveWhitespace       = "unnecessary whitespace"
)

type fixRange struct {
	fixRangeStart token.Pos
	fixRangeEnd   token.Pos
	fix           []byte
}

type issue struct {
	message string

	fixRanges []fixRange
}

type walker struct {
	file     *ast.File
	fset     *token.FileSet
	typeInfo *types.Info
	issues   map[token.Pos]issue
	config   *options
}

func newWalker(file *ast.File, pass *analysis.Pass, cfg *options) *walker {
	return &walker{
		fset:     pass.Fset,
		file:     file,
		typeInfo: pass.TypesInfo,
		issues:   make(map[token.Pos]issue),
		config:   cfg,
	}
}

func (w *walker) Run() {
	ast.Inspect(w.file, func(n ast.Node) bool {
		switch node := n.(type) {
		case *ast.FuncDecl:
			w.checkBlock(node.Body, newCursor([]ast.Stmt{}))
		case *ast.FuncLit:
			w.checkBlock(node.Body, newCursor([]ast.Stmt{}))
		}

		return true
	})
}

func (w *walker) checkStmt(stmt ast.Stmt, cursor *stmtCursor) {

	switch s := stmt.(type) {

	case *ast.IfStmt:
		w.checkIf(s, cursor, false)

	case *ast.ForStmt:
		w.checkFor(s, cursor)

	case *ast.RangeStmt:
		w.checkRange(s, cursor)

	case *ast.SwitchStmt:
		w.checkSwitch(s, cursor)

	case *ast.TypeSwitchStmt:
		w.checkTypeSwitch(s, cursor)

	case *ast.ReturnStmt:
		w.checkReturn(s, cursor)

	case *ast.BranchStmt:
		w.checkBranch(s, cursor)

	case *ast.DeclStmt:
		w.checkDeclStmt(s, cursor)

	case *ast.AssignStmt:
		w.checkAssign(s, cursor)

	case *ast.IncDecStmt:
		w.checkIncDec(s, cursor)

	case *ast.DeferStmt:
		w.checkDefer(s, cursor)

	case *ast.GoStmt:
		w.checkGo(s, cursor)

	case *ast.ExprStmt:
		w.checkExprStmt(s, cursor)

	case *ast.CaseClause:
		w.checkCaseClause(s, cursor)

	case *ast.CommClause:
		w.checkCommClause(s, cursor)

	case *ast.BlockStmt:
		w.checkBlock(s, cursor)

	case *ast.SelectStmt:
		w.checkSelect(s, cursor)

	case *ast.SendStmt:
		w.checkSend(s, cursor)

	case *ast.LabeledStmt:
		w.checkLabel(s, cursor)
	case *ast.EmptyStmt:
	default:
	}
}

func (w *walker) checkBodyBlock(block *ast.BlockStmt) {
	w.walkBody(newBlockCursor(block.List, w.lineFor(block.Rbrace)))
}

func (w *walker) checkBodyStmts(stmts []ast.Stmt) {
	w.walkBody(newCursor(stmts))
}

func (w *walker) walkBody(cursor *stmtCursor) {
	for cursor.Next() {
		w.checkStmt(cursor.Stmt(), cursor)
	}
}

func (w *walker) checkCuddlingBlock(
	stmt ast.Node,
	blockList []ast.Stmt,
	allowedIdents []*ast.Ident,
	cursor *stmtCursor,
) {
	var firstBlockStmt ast.Node
	if len(blockList) > 0 {
		firstBlockStmt = blockList[0]
	}

	w.checkCuddlingMaxAllowed(stmt, firstBlockStmt, allowedIdents, cursor, true)
}

func (w *walker) checkCuddling(stmt ast.Node, cursor *stmtCursor, enforceLimit bool) {
	w.checkCuddlingMaxAllowed(stmt, nil, []*ast.Ident{}, cursor, enforceLimit)
}

func (w *walker) checkCuddlingMaxAllowed(
	stmt ast.Node,
	firstBlockStmt ast.Node,
	allowedIdents []*ast.Ident,
	cursor *stmtCursor,
	enforceLimit bool,
) {
	if _, ok := cursor.Stmt().(*ast.LabeledStmt); ok {
		return
	}

	previousNode := cursor.PreviousNode()
	previousStmtNode := unlabeledStmt(previousNode)
	numStmtsAbove := w.numberOfStatementsAbove(cursor)
	previousIdents := w.identsFromNode(previousStmtNode, true)

	if numStmtsAbove == 0 {
		w.checkError(numStmtsAbove, stmt, previousNode, cursor)
		return
	}

	if w.isLockOrUnlock(stmt, previousStmtNode) {
		return
	}

	_, currIsDefer := stmt.(*ast.DeferStmt)
	_, currIsGo := stmt.(*ast.GoStmt)
	currRelaxesPrevType := currIsDefer || currIsGo

	if !isAssignDeclOrIncDec(previousStmtNode) && !currRelaxesPrevType {
		w.addErrorInvalidTypeCuddle(cursor.Stmt().Pos(), cursor.checkType)
		return
	}

	targetIdents := w.cuddleTargetIdents(stmt, firstBlockStmt, allowedIdents)

	if !identsIntersect(previousIdents, targetIdents) {
		w.addErrorNoIntersection(stmt.Pos(), cursor.checkType)
		return
	}

	if !enforceLimit {
		return
	}

	_, errEnabled := w.config.Checks[kindErr]
	errIdent := w.isErrNotNilCheck(stmt)

	if errEnabled && errIdent != nil && identsIntersect([]*ast.Ident{errIdent}, previousIdents) {
		if numStmtsAbove > 1 {
			if errorNode := cursor.NthPrevious(1); errorNode != nil {
				w.addErrorTooManyStatements(errorNode.Pos(), cursor.checkType)
			}
		}

		return
	}

	if _, ok := w.config.Checks[kindCuddleGroup]; ok {

		sharedCount, stoppedAtNonIntersection := w.countValidCuddledStatements(
			targetIdents,
			cursor,
			currRelaxesPrevType,
			math.MaxInt,
		)
		if stoppedAtNonIntersection || sharedCount > w.config.CuddleMaxStatements {
			w.addErrorTooManyStatements(cursor.Stmt().Pos(), cursor.checkType)
		}

		return
	}

	allowedCount, stoppedAtNonIntersection := w.countValidCuddledStatements(
		targetIdents,
		cursor,
		currRelaxesPrevType,
		w.config.CuddleMaxStatements,
	)
	if numStmtsAbove <= allowedCount {
		return
	}

	errorNode := cursor.NthPrevious(allowedCount)
	if errorNode == nil {
		return
	}

	if stoppedAtNonIntersection {
		w.addErrorVariableNotShared(errorNode.Pos(), cursor.checkType)
	} else {
		w.addErrorTooManyStatements(errorNode.Pos(), cursor.checkType)
	}
}

func (w *walker) cuddleTargetIdents(
	stmt ast.Node,
	firstBlockStmt ast.Node,
	allowedIdents []*ast.Ident,
) []*ast.Ident {
	var idents []*ast.Ident

	if w.config.AllowWholeBlock {
		idents = append(idents, w.identsFromNode(stmt, false)...)
	} else {
		idents = append(idents, w.identsFromNode(stmt, true)...)

		if w.config.AllowFirstInBlock {
			idents = append(idents, w.identsFromNode(firstBlockStmt, true)...)
		}
	}

	idents = append(idents, allowedIdents...)

	return idents
}

func (w *walker) countValidCuddledStatements(
	targetIdents []*ast.Ident,
	cursor *stmtCursor,
	allowAnyStmtType bool,
	limit int,
) (int, bool) {
	defer cursor.Save()()

	currentStmtStartLine := w.lineFor(cursor.Stmt().Pos())
	count := 0

	for cursor.Previous() {
		prevEndLine := w.lineFor(cursor.Stmt().End())
		if prevEndLine != currentStmtStartLine-1 {
			break
		}

		if count >= limit {
			break
		}

		prevNode := cursor.Stmt()
		if !isAssignDeclOrIncDec(prevNode) && !allowAnyStmtType {
			break
		}

		prevIdents := w.identsFromNode(prevNode, true)
		if !identsIntersect(prevIdents, targetIdents) {
			return count, true
		}

		count++
		currentStmtStartLine = w.lineFor(cursor.Stmt().Pos())
	}

	return count, false
}

func (w *walker) checkCuddlingWithoutIntersection(stmt ast.Node, cursor *stmtCursor) {
	if w.numberOfStatementsAbove(cursor) == 0 {
		return
	}

	if _, ok := cursor.Stmt().(*ast.LabeledStmt); ok {
		return
	}

	previousNode := cursor.PreviousNode()

	currAssign, currIsAssign := stmt.(*ast.AssignStmt)
	previousAssign, prevIsAssign := previousNode.(*ast.AssignStmt)
	_, prevIsDecl := previousNode.(*ast.DeclStmt)
	_, prevIsIncDec := previousNode.(*ast.IncDecStmt)

	if _, ok := w.config.Checks[kindDecl]; ok {
		prevIsDecl = false
	}

	if _, ok := w.config.Checks[kindAssignExclusive]; ok {
		prevIsDecl = false
		prevIsIncDec = false

		if prevIsAssign && currIsAssign {
			prevIsAssign = previousAssign.Tok == currAssign.Tok
		}
	}

	prevIsValidType := previousNode == nil || prevIsAssign || prevIsDecl || prevIsIncDec

	if _, ok := w.config.Checks[kindAssignExpr]; !ok {
		if _, ok := previousNode.(*ast.ExprStmt); ok && w.hasIntersection(stmt, previousNode) {
			prevIsValidType = prevIsValidType || ok
		}
	}

	if prevIsValidType {
		return
	}

	if w.isLockOrUnlock(stmt, previousNode) {
		return
	}

	w.addErrorInvalidTypeCuddle(stmt.Pos(), cursor.checkType)
}

func (w *walker) checkBlock(block *ast.BlockStmt, cursor *stmtCursor) {

	if block == nil {
		return
	}

	w.checkBlockLeadingNewline(block)
	w.checkTrailingNewline(block)
	w.checkNewlineAfterBlock(block, cursor)

	w.checkBodyBlock(block)
}

func (w *walker) checkNewlineAfterBlock(block *ast.BlockStmt, cursor *stmtCursor) {
	if _, ok := w.config.Checks[kindAfterBlock]; !ok {
		return
	}

	if cursor.Len() == 0 {
		return
	}

	currentStmt := cursor.Stmt()

	w.checkNewlineAfter(
		block.Rbrace,
		block,
		currentStmt,
		cursor,
		kindAfterBlock,
		func(nextStmt ast.Stmt, previousNode ast.Node) bool {

			if w.isErrNotNilCheck(currentStmt) != nil {
				if deferStmt, ok := nextStmt.(*ast.DeferStmt); ok && previousNode != nil {
					if w.hasIntersection(previousNode, deferStmt) {
						return true
					}
				}
			}

			return false
		},
	)
}

func (w *walker) checkNewlineAfter(
	reportPos token.Pos,
	boundary ast.Node,
	currentStmt ast.Node,
	cursor *stmtCursor,
	check checkKind,
	isException func(nextStmt ast.Stmt, previousNode ast.Node) bool,
) {
	if _, ok := w.config.Checks[check]; !ok {
		return
	}

	if cursor.Len() == 0 {
		return
	}

	defer cursor.Save()()

	previousNode := cursor.PreviousNode()

	if !cursor.Next() {

		if commentPos := w.commentOnLineAfterNodePos(boundary); commentPos != token.NoPos {
			isAfterStmt := commentPos >= currentStmt.End()
			isSameLine := w.lineFor(commentPos) == cursor.rbraceLine
			isUnknownOrNotSameLine := cursor.rbraceLine == 0 || !isSameLine

			if isAfterStmt && isUnknownOrNotSameLine {
				insertPos := w.lineStartOf(commentPos)
				w.addError(
					reportPos,
					insertPos,
					insertPos,
					messageMissingWhitespaceBelow,
					check,
				)
			}
		}

		return
	}

	nextStmt := cursor.Stmt()
	if isException != nil && isException(nextStmt, previousNode) {
		return
	}

	boundaryLine := w.lineFor(boundary.End())
	nextContentPos := nextStmt.Pos()
	nextContentLine := w.lineFor(nextContentPos)

	for _, cg := range w.file.Comments {
		if cg.End() <= boundary.End() {
			continue
		}

		if cg.Pos() < currentStmt.End() {
			continue
		}

		if w.lineFor(cg.End()) == boundaryLine {
			continue
		}

		commentLine := w.lineFor(cg.Pos())
		if commentLine > boundaryLine && commentLine < nextContentLine {
			nextContentPos = cg.Pos()
			nextContentLine = commentLine
		}

		break
	}

	if nextContentLine <= boundaryLine+1 {
		insertPos := w.lineStartOf(nextContentPos)
		w.addError(
			reportPos,
			insertPos,
			insertPos,
			messageMissingWhitespaceBelow,
			check,
		)
	}
}

func (w *walker) checkCaseClause(stmt *ast.CaseClause, cursor *stmtCursor) {
	w.checkCaseLeadingNewline(stmt)

	if w.config.CaseMaxLines != 0 {
		w.checkCaseTrailingNewline(stmt.Body, cursor)
	}

	w.checkBodyStmts(stmt.Body)
}

func (w *walker) checkCommClause(stmt *ast.CommClause, cursor *stmtCursor) {
	w.checkCommLeadingNewline(stmt)

	if w.config.CaseMaxLines != 0 {
		w.checkCaseTrailingNewline(stmt.Body, cursor)
	}

	w.checkBodyStmts(stmt.Body)
}

func (w *walker) checkAssign(stmt *ast.AssignStmt, cursor *stmtCursor) {
	defer w.checkAppend(stmt, cursor)

	if _, ok := w.config.Checks[kindAssign]; !ok {
		return
	}

	cursor.SetChecker(kindAssign)

	w.checkCuddlingWithoutIntersection(stmt, cursor)
}

func (w *walker) checkAppend(stmt *ast.AssignStmt, cursor *stmtCursor) {
	if _, ok := w.config.Checks[kindAppend]; !ok {
		return
	}

	if w.numberOfStatementsAbove(cursor) == 0 {
		return
	}

	previousNode := cursor.PreviousNode()

	var appendNode *ast.CallExpr

	for _, expr := range stmt.Rhs {
		e, ok := expr.(*ast.CallExpr)
		if !ok {
			continue
		}

		if f, ok := e.Fun.(*ast.Ident); ok && f.Name == "append" {
			appendNode = e
			break
		}
	}

	if appendNode == nil {
		return
	}

	if !w.hasIntersection(appendNode, previousNode) {
		w.addErrorNoIntersection(stmt.Pos(), kindAppend)
	}
}

func (w *walker) checkBranch(stmt *ast.BranchStmt, cursor *stmtCursor) {
	if _, ok := w.config.Checks[kindBranch]; !ok {
		return
	}

	cursor.SetChecker(kindBranch)

	if w.numberOfStatementsAbove(cursor) == 0 {
		return
	}

	lastStmtInBlock := cursor.statements[len(cursor.statements)-1]
	firstStmts := cursor.Nth(0)

	if w.lineFor(lastStmtInBlock.End())-w.lineFor(firstStmts.Pos()) < w.config.BranchMaxLines {
		return
	}

	w.addErrorTooManyLines(stmt.Pos(), cursor.checkType)
}

func (w *walker) checkDeclStmt(stmt *ast.DeclStmt, cursor *stmtCursor) {
	defer func() {

		lastDecl, ok := cursor.Stmt().(*ast.DeclStmt)
		if !ok {
			lastDecl = stmt
		}

		w.checkAfterDecl(lastDecl, cursor)
	}()

	if _, ok := w.config.Checks[kindDecl]; !ok {
		return
	}

	cursor.SetChecker(kindDecl)

	if w.numberOfStatementsAbove(cursor) == 0 {
		return
	}

	if w.maybeGroupDecl(stmt, cursor) {
		return
	}

	w.addErrorNeverAllow(stmt.Pos(), cursor.checkType)
}

func (w *walker) checkAfterDecl(stmt *ast.DeclStmt, cursor *stmtCursor) {
	w.checkNewlineAfter(
		stmt.End(),
		stmt,
		stmt,
		cursor,
		kindAfterDecl,
		func(nextStmt ast.Stmt, _ ast.Node) bool {
			nextDecl, ok := nextStmt.(*ast.DeclStmt)
			if !ok {
				return false
			}

			currGen, currOK := stmt.Decl.(*ast.GenDecl)
			nextGen, nextOK := nextDecl.Decl.(*ast.GenDecl)

			return currOK && nextOK && currGen.Tok == nextGen.Tok
		},
	)
}

func (w *walker) checkDefer(stmt *ast.DeferStmt, cursor *stmtCursor) {
	defer w.checkAfterDefer(stmt, cursor)

	if _, ok := w.config.Checks[kindDefer]; !ok {
		return
	}

	cursor.SetChecker(kindDefer)

	previousNode := cursor.PreviousNode()
	_, previousIsDefer := previousNode.(*ast.DeferStmt)
	_, previousIsIf := previousNode.(*ast.IfStmt)

	if previousIsIf && w.numberOfStatementsAbove(cursor) >= 2 {
		defer cursor.Save()()

		cursor.Previous()
		cursor.Previous()

		if w.hasIntersection(cursor.Stmt(), stmt) {
			return
		}
	}

	if previousIsDefer {
		return
	}

	if funcLit, ok := stmt.Call.Fun.(*ast.FuncLit); ok {
		w.checkCuddlingBlock(stmt, funcLit.Body.List, []*ast.Ident{}, cursor)
		return
	}

	w.checkCuddling(stmt, cursor, true)
}

func (w *walker) checkAfterDefer(stmt *ast.DeferStmt, cursor *stmtCursor) {
	w.checkNewlineAfter(
		stmt.End(),
		stmt,
		stmt,
		cursor,
		kindAfterDefer,
		func(nextStmt ast.Stmt, _ ast.Node) bool {
			_, ok := nextStmt.(*ast.DeferStmt)
			return ok
		},
	)
}

func (w *walker) checkError(
	stmtsAbove int,
	ifStmt ast.Node,
	previousNode ast.Node,
	cursor *stmtCursor,
) {
	if _, ok := w.config.Checks[kindErr]; !ok {
		return
	}

	if stmtsAbove > 0 {
		return
	}

	if _, ok := cursor.Stmt().(*ast.LabeledStmt); ok {
		return
	}

	defer cursor.Save()()

	errIdent := w.isErrNotNilCheck(ifStmt)
	if errIdent == nil {
		return
	}

	previousIdents := []*ast.Ident{}

	if assign, ok := previousNode.(*ast.AssignStmt); ok {
		for _, lhs := range assign.Lhs {
			previousIdents = append(previousIdents, w.identsFromNode(lhs, true)...)
		}
	}

	if decl, ok := previousNode.(*ast.DeclStmt); ok {
		if genDecl, ok := decl.Decl.(*ast.GenDecl); ok {
			for _, spec := range genDecl.Specs {
				if vs, ok := spec.(*ast.ValueSpec); ok {
					previousIdents = append(previousIdents, vs.Names...)
				}
			}
		}
	}

	if !identsIntersect([]*ast.Ident{errIdent}, previousIdents) {
		return
	}

	cursor.SetChecker(kindErr)

	previousEndLine := w.lineFor(previousNode.End())

	for _, cg := range w.file.Comments {
		if cg.Pos() >= ifStmt.Pos() {
			break
		}

		if cg.Pos() < previousNode.End() || cg.End() > ifStmt.Pos() {
			continue
		}

		if w.lineFor(cg.End()) != previousEndLine {
			return
		}

	}

	ifStmtLine := w.lineFor(ifStmt.Pos())
	file := w.fset.File(ifStmt.Pos())

	removeStart := file.LineStart(previousEndLine + 1)
	removeEnd := file.LineStart(ifStmtLine)
	w.addErrorRemoveNewline(removeStart, removeEnd, cursor.checkType)

	cursor.Previous()

	if w.numberOfStatementsAbove(cursor) > 0 {
		insertPos := w.lineStartOf(previousNode.Pos())
		w.addError(removeStart, insertPos, insertPos, messageMissingWhitespaceAbove, cursor.checkType)
	}
}

func (w *walker) checkExprStmt(stmt *ast.ExprStmt, cursor *stmtCursor) {
	defer w.checkAfterExpr(stmt, cursor)

	if _, ok := w.config.Checks[kindExpr]; !ok {
		return
	}

	cursor.SetChecker(kindExpr)

	if _, ok := cursor.PreviousNode().(*ast.ExprStmt); !ok {
		w.checkCuddling(stmt, cursor, false)
	}
}

func (w *walker) checkAfterExpr(stmt *ast.ExprStmt, cursor *stmtCursor) {
	w.checkNewlineAfter(
		stmt.End(),
		stmt,
		stmt,
		cursor,
		kindAfterExpr,
		func(nextStmt ast.Stmt, _ ast.Node) bool {

			if _, ok := nextStmt.(*ast.ExprStmt); ok {
				return true
			}

			if deferStmt, ok := nextStmt.(*ast.DeferStmt); ok {
				return w.hasIntersection(stmt, deferStmt)
			}

			return false
		},
	)
}

func (w *walker) checkFor(stmt *ast.ForStmt, cursor *stmtCursor) {
	w.maybeCheckBlock(stmt, stmt.Body, cursor, kindFor)
}

func (w *walker) checkGo(stmt *ast.GoStmt, cursor *stmtCursor) {
	defer w.checkAfterGo(stmt, cursor)

	if _, ok := w.config.Checks[kindGo]; !ok {
		return
	}

	cursor.SetChecker(kindGo)

	if _, ok := cursor.PreviousNode().(*ast.GoStmt); ok {
		return
	}

	if funcLit, ok := stmt.Call.Fun.(*ast.FuncLit); ok {
		w.checkCuddlingBlock(stmt, funcLit.Body.List, []*ast.Ident{}, cursor)
		return
	}

	w.checkCuddling(stmt, cursor, true)
}

func (w *walker) checkAfterGo(stmt *ast.GoStmt, cursor *stmtCursor) {
	w.checkNewlineAfter(
		stmt.End(),
		stmt,
		stmt,
		cursor,
		kindAfterGo,
		func(nextStmt ast.Stmt, _ ast.Node) bool {
			_, ok := nextStmt.(*ast.GoStmt)
			return ok
		},
	)
}

func (w *walker) checkIf(stmt *ast.IfStmt, cursor *stmtCursor, isElse bool) {

	w.checkBlock(stmt.Body, cursor)

	switch v := stmt.Else.(type) {

	case *ast.IfStmt:
		w.checkIf(v, cursor, true)

	case *ast.BlockStmt:
		w.checkBlock(v, cursor)
	}

	if _, ok := w.config.Checks[kindIf]; !isElse && ok {
		cursor.SetChecker(kindIf)
		w.checkCuddlingBlock(stmt, stmt.Body.List, []*ast.Ident{}, cursor)
	} else if _, ok := w.config.Checks[kindErr]; !isElse && ok {
		previousNode := cursor.PreviousNode()

		w.checkError(
			w.numberOfStatementsAbove(cursor),
			stmt,
			previousNode,
			cursor,
		)
	}
}

func (w *walker) checkIncDec(stmt *ast.IncDecStmt, cursor *stmtCursor) {
	if _, ok := w.config.Checks[kindIncDec]; !ok {
		return
	}

	cursor.SetChecker(kindIncDec)

	w.checkCuddlingWithoutIntersection(stmt, cursor)
}

func (w *walker) checkLabel(stmt *ast.LabeledStmt, cursor *stmtCursor) {

	defer w.checkStmt(stmt.Stmt, cursor)

	if _, ok := w.config.Checks[kindLabel]; !ok {
		return
	}

	cursor.SetChecker(kindLabel)

	if w.numberOfStatementsAbove(cursor) == 0 {
		return
	}

	w.addErrorNeverAllow(stmt.Pos(), cursor.checkType)
}

func (w *walker) checkRange(stmt *ast.RangeStmt, cursor *stmtCursor) {
	w.maybeCheckBlock(stmt, stmt.Body, cursor, kindRange)
}

func (w *walker) checkReturn(stmt *ast.ReturnStmt, cursor *stmtCursor) {
	if _, ok := w.config.Checks[kindReturn]; !ok {
		return
	}

	cursor.SetChecker(kindReturn)

	if cursor.Len() <= 1 {
		return
	}

	if w.numberOfStatementsAbove(cursor) == 0 {
		return
	}

	firstStmts := cursor.Nth(0)
	if w.lineFor(stmt.End())-w.lineFor(firstStmts.Pos()) < w.config.BranchMaxLines {
		return
	}

	w.addErrorTooManyLines(stmt.Pos(), cursor.checkType)
}

func (w *walker) checkSelect(stmt *ast.SelectStmt, cursor *stmtCursor) {
	w.maybeCheckBlock(stmt, stmt.Body, cursor, kindSelect)
}

func (w *walker) checkSend(stmt *ast.SendStmt, cursor *stmtCursor) {
	if _, ok := w.config.Checks[kindSend]; !ok {
		return
	}

	cursor.SetChecker(kindSend)

	var stmts []ast.Stmt

	ast.Inspect(stmt.Value, func(n ast.Node) bool {
		if b, ok := n.(*ast.BlockStmt); ok {
			stmts = b.List
			return false
		}

		return true
	})

	w.checkCuddlingBlock(stmt, stmts, []*ast.Ident{}, cursor)
}

func (w *walker) checkSwitch(stmt *ast.SwitchStmt, cursor *stmtCursor) {
	w.maybeCheckBlock(stmt, stmt.Body, cursor, kindSwitch)
}

func (w *walker) checkTypeSwitch(stmt *ast.TypeSwitchStmt, cursor *stmtCursor) {
	w.maybeCheckBlock(stmt, stmt.Body, cursor, kindTypeSwitch)
}

func (w *walker) checkCaseTrailingNewline(body []ast.Stmt, cursor *stmtCursor) {
	if len(body) == 0 {
		return
	}

	defer cursor.Save()()

	if !cursor.Next() {
		return
	}

	var nextCase ast.Node

	switch n := cursor.Stmt().(type) {
	case *ast.CaseClause:
		nextCase = n
	case *ast.CommClause:
		nextCase = n
	default:
		return
	}

	var (
		firstStmt  = body[0]
		lastStmt   = body[len(body)-1]
		totalLines = w.lineFor(nextCase.Pos()) - w.lineFor(firstStmt.Pos())
	)

	if totalLines < w.config.CaseMaxLines {
		return
	}

	var (
		lastStmtEndLine = w.lineFor(lastStmt.End())
		nextCaseLine    = w.lineFor(nextCase.Pos())
		nextCaseCol     = w.fset.PositionFor(nextCase.Pos(), false).Column
	)

	var (
		lastStmtOrCommentEnd         = lastStmt.End()
		nextCaseOrLeftAlignedComment = nextCase.Pos()
		lastLeftAlignedCommentEnd    = token.NoPos
	)

	for _, commentGroup := range w.file.Comments {
		if commentGroup.Pos() >= nextCase.Pos() {
			break
		}

		if commentGroup.End() <= lastStmt.End() {
			continue
		}

		for _, comment := range commentGroup.List {
			commentLine := w.lineFor(comment.Pos())
			if commentLine <= lastStmtEndLine || commentLine >= nextCaseLine {
				continue
			}

			col := w.fset.PositionFor(comment.Pos(), false).Column
			if col <= nextCaseCol {

				if lastLeftAlignedCommentEnd == token.NoPos {
					nextCaseOrLeftAlignedComment = comment.Pos()
				}

				lastLeftAlignedCommentEnd = comment.End()
			} else {

				lastStmtOrCommentEnd = comment.End()
			}
		}
	}

	lastStmtOrCommentLine := w.lineFor(lastStmtOrCommentEnd)
	nextCaseOrLeadingCommentLine := w.lineFor(nextCaseOrLeftAlignedComment)

	if lastLeftAlignedCommentEnd != token.NoPos {
		lastLeadingEndLine := w.lineFor(lastLeftAlignedCommentEnd)

		if lastLeadingEndLine < nextCaseLine-1 {
			file := w.fset.File(nextCase.Pos())
			w.addErrorRemoveNewline(file.LineStart(lastLeadingEndLine+1), file.LineStart(nextCaseLine), kindCaseTrailingNewline)
		}
	}

	if nextCaseOrLeadingCommentLine > lastStmtOrCommentLine+1 {
		return
	}

	insertPos := w.lineStartOf(nextCaseOrLeftAlignedComment)
	w.addError(lastStmtOrCommentEnd, insertPos, insertPos, messageMissingWhitespaceBelow, kindCaseTrailingNewline)
}

func (w *walker) checkBlockLeadingNewline(body *ast.BlockStmt) {
	w.checkLeadingNewline(body.Lbrace, body.List)
}

func (w *walker) checkCaseLeadingNewline(caseClause *ast.CaseClause) {
	w.checkLeadingNewline(caseClause.Colon, caseClause.Body)
}

func (w *walker) checkCommLeadingNewline(commClause *ast.CommClause) {
	w.checkLeadingNewline(commClause.Colon, commClause.Body)
}

func (w *walker) checkLeadingNewline(startPos token.Pos, body []ast.Stmt) {
	if _, ok := w.config.Checks[kindLeadingWhitespace]; !ok {
		return
	}

	if len(body) == 0 {
		return
	}

	var (
		openLine        = w.lineFor(startPos)
		firstStmtPos    = body[0].Pos()
		firstStmtLine   = w.lineFor(firstStmtPos)
		leadingComments []*ast.CommentGroup
	)

	for _, cg := range w.file.Comments {
		if cg.Pos() >= firstStmtPos {
			break
		}

		if cg.Pos() > startPos {
			leadingComments = append(leadingComments, cg)
		}
	}

	if len(leadingComments) == 0 {
		if firstStmtLine := w.lineFor(firstStmtPos); firstStmtLine > openLine+1 {
			file := w.fset.File(startPos)
			w.addErrorRemoveNewline(
				file.LineStart(openLine+1),
				file.LineStart(firstStmtLine),
				kindLeadingWhitespace,
			)
		}

		return
	}

	var (
		firstContentLine   = firstStmtLine
		lastCommentEndLine = openLine
	)

	for _, comment := range leadingComments {
		startLine := w.lineFor(comment.Pos())
		endLine := w.lineFor(comment.End())

		if startLine > openLine && startLine < firstContentLine {
			firstContentLine = startLine
		}

		if endLine > lastCommentEndLine {
			lastCommentEndLine = endLine
		}
	}

	file := w.fset.File(startPos)

	if firstContentLine > openLine+1 {
		w.addErrorRemoveNewline(
			file.LineStart(openLine+1),
			file.LineStart(firstContentLine),
			kindLeadingWhitespace,
		)
	}

	if lastCommentEndLine > openLine && firstStmtLine > lastCommentEndLine+1 {
		w.addErrorRemoveNewline(
			file.LineStart(lastCommentEndLine+1),
			file.LineStart(firstStmtLine),
			kindLeadingWhitespace,
		)
	}
}

func (w *walker) checkTrailingNewline(body *ast.BlockStmt) {
	if _, ok := w.config.Checks[kindTrailingWhitespace]; !ok {
		return
	}

	if len(body.List) == 0 {
		return
	}

	lastStmt := body.List[len(body.List)-1]

	if _, ok := lastStmt.(*ast.CaseClause); ok {
		return
	}

	lastContentPos := lastStmt.End()

	if l, ok := lastStmt.(*ast.LabeledStmt); ok {
		if _, ok := l.Stmt.(*ast.EmptyStmt); ok {
			lastContentPos = lastStmt.Pos()
		}
	}

	for _, cg := range w.file.Comments {
		if cg.End() <= lastContentPos {
			continue
		}

		if cg.Pos() >= body.Rbrace {
			break
		}

		if cg.End() < body.Rbrace {
			lastContentPos = cg.End()
		}
	}

	closingLine := w.lineFor(body.Rbrace)
	lastContentLine := w.lineFor(lastContentPos)

	if closingLine > lastContentLine+1 {
		file := w.fset.File(body.Rbrace)
		removeStart := file.LineStart(lastContentLine + 1)
		removeEnd := file.LineStart(closingLine)
		w.addErrorRemoveNewline(removeStart, removeEnd, kindTrailingWhitespace)
	}
}

func (w *walker) maybeGroupDecl(stmt *ast.DeclStmt, cursor *stmtCursor) bool {
	firstNode := asGenDeclWithValueSpecs(cursor.PreviousNode())
	if firstNode == nil {
		return false
	}

	currentNode := asGenDeclWithValueSpecs(stmt)
	if currentNode == nil {
		return false
	}

	if firstNode.Tok != currentNode.Tok {
		return false
	}

	specs := slices.Concat(firstNode.Specs, currentNode.Specs)

	reportNodes := []ast.Node{currentNode}
	lastNode := currentNode

	for {
		nextPeeked := cursor.NextNode()
		if nextPeeked == nil {
			break
		}

		if w.lineFor(lastNode.End()) < w.lineFor(nextPeeked.Pos())-1 {
			break
		}

		nextNode := asGenDeclWithValueSpecs(nextPeeked)
		if nextNode == nil {
			break
		}

		if nextNode.Tok != firstNode.Tok {
			break
		}

		cursor.Next()

		specs = append(specs, nextNode.Specs...)
		reportNodes = append(reportNodes, nextNode)
		lastNode = nextNode
	}

	var buf bytes.Buffer
	fmt.Fprintf(&buf, "%s (\n", firstNode.Tok)

	for _, spec := range specs {
		var specBuf bytes.Buffer
		if err := format.Node(&specBuf, w.fset, spec); err != nil {
			return false
		}

		buf.Write(specBuf.Bytes())
		buf.WriteByte('\n')
	}

	buf.WriteByte(')')

	for _, n := range reportNodes {
		w.addErrorWithMessageAndFix(
			n.Pos(),
			firstNode.Pos(),
			lastNode.End(),
			fmt.Sprintf("%s (never cuddle %s)", messageMissingWhitespaceAbove, kindDecl),
			buf.Bytes(),
		)
	}

	return true
}

func (w *walker) maybeCheckBlock(
	node ast.Node,
	blockStmt *ast.BlockStmt,
	cursor *stmtCursor,
	check checkKind,
) {
	w.checkBlock(blockStmt, cursor)

	if _, ok := w.config.Checks[check]; ok {
		cursor.SetChecker(check)

		var (
			blockList     []ast.Stmt
			allowedIdents []*ast.Ident
		)

		if check != kindSwitch && check != kindTypeSwitch && check != kindSelect {
			blockList = blockStmt.List
		} else {
			allowedIdents = w.identsFromCaseArms(node)
		}

		w.checkCuddlingBlock(node, blockList, allowedIdents, cursor)
	}
}

func (w *walker) numberOfStatementsAbove(cursor *stmtCursor) int {
	defer cursor.Save()()

	statementsWithoutNewlines := 0
	currentStmtStartLine := w.lineFor(cursor.Stmt().Pos())

	for cursor.Previous() {
		previousStmtEndLine := w.lineFor(cursor.Stmt().End())
		if previousStmtEndLine != currentStmtStartLine-1 {
			break
		}

		currentStmtStartLine = w.lineFor(cursor.Stmt().Pos())
		statementsWithoutNewlines++
	}

	return statementsWithoutNewlines
}

func (w *walker) lineFor(pos token.Pos) int {
	return w.fset.PositionFor(pos, false).Line
}

func (w *walker) lineStartOf(pos token.Pos) token.Pos {
	return w.fset.File(pos).LineStart(w.lineFor(pos))
}

func (w *walker) implementsErr(node *ast.Ident) bool {
	typeInfo := w.typeInfo.TypeOf(node)
	if typeInfo == nil {
		return false
	}

	errorType, ok := types.Universe.Lookup("error").Type().Underlying().(*types.Interface)
	if !ok {
		return false
	}

	return types.Implements(typeInfo, errorType)
}

func (w *walker) commentOnLineAfterNodePos(node ast.Node) token.Pos {
	nodeEndLine := w.lineFor(node.End())

	for _, cg := range w.file.Comments {
		if cg.End() <= node.End() {
			continue
		}

		commentLine := w.lineFor(cg.Pos())
		if commentLine == nodeEndLine {
			continue
		}

		if commentLine == nodeEndLine+1 {
			return cg.Pos()
		}

		break
	}

	return token.NoPos
}

func (w *walker) addErrorInvalidTypeCuddle(pos token.Pos, ct checkKind) {
	reportMessage := fmt.Sprintf("%s (invalid statement above %s)", messageMissingWhitespaceAbove, ct)
	insertPos := w.lineStartOf(pos)
	w.addErrorWithMessage(pos, insertPos, insertPos, reportMessage)
}

func (w *walker) addErrorTooManyStatements(pos token.Pos, ct checkKind) {
	reportMessage := fmt.Sprintf("%s (too many statements above %s)", messageMissingWhitespaceAbove, ct)
	insertPos := w.lineStartOf(pos)
	w.addErrorWithMessage(pos, insertPos, insertPos, reportMessage)
}

func (w *walker) addErrorNoIntersection(pos token.Pos, ct checkKind) {
	reportMessage := fmt.Sprintf("%s (no shared variables above %s)", messageMissingWhitespaceAbove, ct)
	insertPos := w.lineStartOf(pos)
	w.addErrorWithMessage(pos, insertPos, insertPos, reportMessage)
}

func (w *walker) addErrorVariableNotShared(pos token.Pos, ct checkKind) {
	reportMessage := fmt.Sprintf("%s (variable not shared with %s)", messageMissingWhitespaceAbove, ct)
	insertPos := w.lineStartOf(pos)
	w.addErrorWithMessage(pos, insertPos, insertPos, reportMessage)
}

func (w *walker) addErrorTooManyLines(pos token.Pos, ct checkKind) {
	reportMessage := fmt.Sprintf("%s (too many lines above %s)", messageMissingWhitespaceAbove, ct)
	insertPos := w.lineStartOf(pos)
	w.addErrorWithMessage(pos, insertPos, insertPos, reportMessage)
}

func (w *walker) addErrorNeverAllow(pos token.Pos, ct checkKind) {
	reportMessage := fmt.Sprintf("%s (never cuddle %s)", messageMissingWhitespaceAbove, ct)
	insertPos := w.lineStartOf(pos)
	w.addErrorWithMessage(pos, insertPos, insertPos, reportMessage)
}

func (w *walker) addError(report, start, end token.Pos, message string, ct checkKind) {
	reportMessage := fmt.Sprintf("%s (%s)", message, ct)
	w.addErrorWithMessage(report, start, end, reportMessage)
}

func (w *walker) addErrorRemoveNewline(start, end token.Pos, ct checkKind) {
	reportMessage := fmt.Sprintf("%s (%s)", messageRemoveWhitespace, ct)
	w.addErrorWithMessageAndFix(start, start, end, reportMessage, []byte{})
}

func (w *walker) addErrorWithMessage(report, start, end token.Pos, message string) {
	w.addErrorWithMessageAndFix(report, start, end, message, []byte("\n"))
}

func (w *walker) addErrorWithMessageAndFix(report, start, end token.Pos, message string, fix []byte) {
	iss, ok := w.issues[report]
	if !ok {
		iss = issue{
			message:   message,
			fixRanges: []fixRange{},
		}
	}

	for _, existing := range iss.fixRanges {
		if start < existing.fixRangeEnd && end > existing.fixRangeStart {
			return
		}
	}

	iss.fixRanges = append(iss.fixRanges, fixRange{
		fixRangeStart: start,
		fixRangeEnd:   end,
		fix:           fix,
	})

	w.issues[report] = iss
}

func isAssignDeclOrIncDec(n ast.Node) bool {
	_, a := n.(*ast.AssignStmt)
	_, d := n.(*ast.DeclStmt)
	_, i := n.(*ast.IncDecStmt)

	return a || d || i
}

func asGenDeclWithValueSpecs(n ast.Node) *ast.GenDecl {
	decl, ok := n.(*ast.DeclStmt)
	if !ok {
		return nil
	}

	genDecl, ok := decl.Decl.(*ast.GenDecl)
	if !ok {
		return nil
	}

	for _, spec := range genDecl.Specs {

		valueSpec, ok := spec.(*ast.ValueSpec)
		if !ok {
			return nil
		}

		if valueSpec.Doc != nil || valueSpec.Comment != nil {
			return nil
		}
	}

	return genDecl
}

func (w *walker) hasIntersection(a, b ast.Node) bool {
	aI := w.identsFromNode(a, true)
	bI := w.identsFromNode(b, true)

	return identsIntersect(aI, bI)
}

func identsIntersect(a, b []*ast.Ident) bool {
	for _, as := range a {
		for _, bs := range b {
			if as.Name == bs.Name {
				return true
			}
		}
	}

	return false
}

func unlabeledStmt(node ast.Node) ast.Node {
	for {
		labeled, ok := node.(*ast.LabeledStmt)
		if !ok {
			return node
		}

		node = labeled.Stmt
	}
}

func isTypeOrPredeclConst(obj types.Object) bool {
	switch o := obj.(type) {
	case *types.TypeName:

		return true
	case *types.Const:

		return o.Parent() == types.Universe
	case *types.Nil:
		return true
	case *types.PkgName:

		return true
	default:
		return false
	}
}

func (w *walker) identsFromNode(node ast.Node, skipBlock bool) []*ast.Ident {
	var (
		idents []*ast.Ident
		seen   = map[string]struct{}{}
	)

	if node == nil {
		return idents
	}

	addIdent := func(ident *ast.Ident) {
		if ident == nil {
			return
		}

		name := ident.Name
		if name == "" || name == "_" {
			return
		}

		if _, ok := seen[name]; ok {
			return
		}

		idents = append(idents, ident)
		seen[name] = struct{}{}
	}

	ast.Inspect(node, func(n ast.Node) bool {
		if skipBlock {
			if _, ok := n.(*ast.BlockStmt); ok {
				return false
			}
		}

		ident, ok := n.(*ast.Ident)
		if !ok {
			return true
		}

		var typesObject types.Object
		if obj := w.typeInfo.Uses[ident]; obj != nil {
			typesObject = obj
		} else if obj := w.typeInfo.Defs[ident]; obj != nil {
			typesObject = obj
		}

		if typesObject == nil {
			addIdent(ident)
			return true
		}

		if isTypeOrPredeclConst(typesObject) {
			return true
		}

		addIdent(ident)

		return true
	})

	return idents
}

func (w *walker) identsFromCaseArms(node ast.Node) []*ast.Ident {
	var (
		idents []*ast.Ident
		nodes  []ast.Stmt
		seen   = map[string]struct{}{}

		addUnseen = func(node ast.Node) {
			for _, ident := range w.identsFromNode(node, true) {
				if _, ok := seen[ident.Name]; ok {
					continue
				}

				seen[ident.Name] = struct{}{}
				idents = append(idents, ident)
			}
		}
	)

	switch v := node.(type) {
	case *ast.SwitchStmt:
		nodes = v.Body.List
	case *ast.TypeSwitchStmt:
		nodes = v.Body.List
	case *ast.SelectStmt:
		nodes = v.Body.List
	default:
		return idents
	}

	for _, node := range nodes {
		switch n := node.(type) {
		case *ast.CommClause:
			addUnseen(n.Comm)
		case *ast.CaseClause:
			for _, n := range n.List {
				addUnseen(n)
			}
		default:
			continue
		}
	}

	return idents
}

func hasSelectorCall(node ast.Node, selectorNames []string) bool {
	var found bool

	ast.Inspect(node, func(n ast.Node) bool {
		if found {
			return false
		}

		if _, ok := n.(*ast.BlockStmt); ok {
			return false
		}

		if sel, ok := n.(*ast.SelectorExpr); ok {
			found = slices.Contains(selectorNames, sel.Sel.Name)
			return false
		}

		return true
	})

	return found
}

func (w *walker) isLockOrUnlock(current, previous ast.Node) bool {

	if _, ok := current.(*ast.ExprStmt); ok {
		return hasSelectorCall(current, []string{"Unlock", "RWUnlock"})
	}

	if previous != nil {
		return hasSelectorCall(previous, []string{"Lock", "RWLock", "TryLock"})
	}

	return false
}

func (w *walker) isErrNotNilCheck(stmt ast.Node) *ast.Ident {
	ifStmt, ok := stmt.(*ast.IfStmt)
	if !ok {
		return nil
	}

	if ifStmt.Init != nil {
		return nil
	}

	binaryExpr, ok := ifStmt.Cond.(*ast.BinaryExpr)
	if !ok {
		return nil
	}

	if binaryExpr.Op != token.NEQ && binaryExpr.Op != token.EQL {
		return nil
	}

	xIdent, ok := binaryExpr.X.(*ast.Ident)
	if !ok {
		return nil
	}

	if !w.implementsErr(xIdent) {
		return nil
	}

	yIdent, ok := binaryExpr.Y.(*ast.Ident)
	if !ok {
		return nil
	}

	if yIdent.Name != "nil" {
		return nil
	}

	return xIdent
}
