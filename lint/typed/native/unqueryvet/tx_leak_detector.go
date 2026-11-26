package unqueryvet

import (
	"fmt"
	"go/ast"
	"go/token"
	"strings"

	"golang.org/x/tools/go/analysis"
)

type txLeakSeverity string

const (
	txLeakSeverityCritical txLeakSeverity = "critical"
	txLeakSeverityHigh     txLeakSeverity = "high"
	txLeakSeverityMedium   txLeakSeverity = "medium"
	txLeakSeverityLow      txLeakSeverity = "low"
)

type txLeakViolation struct {
	Pos           token.Pos
	End           token.Pos
	Message       string
	Severity      txLeakSeverity
	ViolationType string
	TxVarName     string
	Suggestion    string
}

type txState struct {
	VarName               string
	BeginPos              token.Pos
	BeginEnd              token.Pos
	HasCommit             bool
	HasRollback           bool
	HasDefer              bool
	HasDeferredCommit     bool
	IsReturned            bool
	IsReturnedInClosure   bool
	IsCallback            bool
	IsPassedToFunc        bool
	IsSentToChannel       bool
	IsStoredInStruct      bool
	IsStoredInCollection  bool
	IsCapturedByGoroutine bool
	IsShadowed            bool
	ShadowedBy            token.Pos
	HasPanicPath          bool
	HasFatalPath          bool
	HasEarlyReturn        bool
	CommitInConditional   bool
	CommitInSwitch        bool
	CommitInSelect        bool
	CommitInLoop          bool
	IsReassigned          bool
	CommitErrorIgnored    bool
	RollbackErrorIgnored  bool
	HasDeferInLoop        bool
	Scope                 int
}

type txLeakDetector struct {
	beginMethods map[string]bool

	commitMethods map[string]bool

	rollbackMethods map[string]bool

	callbackMethods map[string]bool

	txStates map[string]*txState

	scopeDepth int

	txScopes map[string][]int
}

func newTxLeakDetector() *txLeakDetector {
	return &txLeakDetector{
		beginMethods: map[string]bool{

			"Begin":   true,
			"BeginTx": true,

			"BeginTxx":    true,
			"Beginx":      true,
			"MustBegin":   true,
			"MustBeginTx": true,

			"BeginFunc": true,

			"RunInTx": true,

			"Tx": true,

			"NewTx": true,
		},
		commitMethods: map[string]bool{
			"Commit": true,
		},
		rollbackMethods: map[string]bool{
			"Rollback": true,
		},
		callbackMethods: map[string]bool{

			"Transaction":      true,
			"RunInTransaction": true,
			"BeginFunc":        true,
			"BeginTxFunc":      true,
			"RunInTx":          true,
			"WithTx":           true,
			"InTransaction":    true,
			"Transactional":    true,
			"ExecTx":           true,
			"DoInTx":           true,
		},
		txStates: make(map[string]*txState),
		txScopes: make(map[string][]int),
	}
}

func (d *txLeakDetector) checkTxLeaks(pass *analysis.Pass, file *ast.File) []txLeakViolation {
	var violations []txLeakViolation

	for _, decl := range file.Decls {
		funcDecl, ok := decl.(*ast.FuncDecl)
		if !ok || funcDecl.Body == nil {
			continue
		}

		if isTestFunction(funcDecl) {
			continue
		}

		if isTestHelperFunction(funcDecl) {
			continue
		}

		violations = append(violations, d.analyzeFunction(funcDecl)...)
	}

	return violations
}

func isTestFunction(funcDecl *ast.FuncDecl) bool {
	name := funcDecl.Name.Name

	if strings.HasPrefix(name, "Example") {
		return true
	}

	isTestPrefix := strings.HasPrefix(name, "Test") ||
		strings.HasPrefix(name, "Benchmark") ||
		strings.HasPrefix(name, "Fuzz")

	if !isTestPrefix {
		return false
	}

	if funcDecl.Type.Params == nil || len(funcDecl.Type.Params.List) == 0 {
		return false
	}

	firstParam := funcDecl.Type.Params.List[0]
	if firstParam.Type == nil {
		return false
	}

	starExpr, ok := firstParam.Type.(*ast.StarExpr)
	if !ok {
		return false
	}

	selExpr, ok := starExpr.X.(*ast.SelectorExpr)
	if !ok {
		return false
	}

	ident, ok := selExpr.X.(*ast.Ident)
	if !ok {
		return false
	}

	if ident.Name != "testing" {
		return false
	}

	expectedType := ""
	if strings.HasPrefix(name, "Test") {
		expectedType = "T"
	} else if strings.HasPrefix(name, "Benchmark") {
		expectedType = "B"
	} else if strings.HasPrefix(name, "Fuzz") {
		expectedType = "F"
	}

	return selExpr.Sel.Name == expectedType
}

func isTestHelperFunction(funcDecl *ast.FuncDecl) bool {
	if funcDecl.Type.Params == nil || len(funcDecl.Type.Params.List) == 0 {
		return false
	}

	firstParam := funcDecl.Type.Params.List[0]
	if firstParam.Type == nil {
		return false
	}

	starExpr, ok := firstParam.Type.(*ast.StarExpr)
	if !ok {
		return false
	}

	selExpr, ok := starExpr.X.(*ast.SelectorExpr)
	if !ok {
		return false
	}

	ident, ok := selExpr.X.(*ast.Ident)
	if !ok {
		return false
	}

	if ident.Name == "testing" {
		switch selExpr.Sel.Name {
		case "T", "B", "F", "M":
			return true
		}
	}

	return false
}

func (d *txLeakDetector) analyzeFunction(funcDecl *ast.FuncDecl) []txLeakViolation {

	d.txStates = make(map[string]*txState)
	d.txScopes = make(map[string][]int)
	d.scopeDepth = 0

	d.findTransactionBeginsWithScope(funcDecl)

	if len(d.txStates) == 0 {
		return nil
	}

	d.detectCallbackPatterns(funcDecl)

	d.trackCommitRollback(funcDecl)

	d.checkReturnStatements(funcDecl)

	d.checkFunctionParameters(funcDecl)

	d.checkStructFieldStorage(funcDecl)

	d.checkChannelSend(funcDecl)

	d.checkGoroutineCaptures(funcDecl)

	d.checkPanicPaths(funcDecl)

	d.checkEarlyReturns(funcDecl)

	d.checkConditionalCommits(funcDecl)

	d.checkSwitchCaseCommits(funcDecl)

	d.checkSelectCaseCommits(funcDecl)

	d.checkFatalPaths(funcDecl)

	d.checkLoopCommits(funcDecl)

	d.checkVariableReassignment(funcDecl)

	d.checkCommitErrorIgnored(funcDecl)

	d.checkRollbackErrorIgnored(funcDecl)

	d.checkDeferInLoop(funcDecl)

	return d.generateViolations()
}

func (d *txLeakDetector) findTransactionBeginsWithScope(funcDecl *ast.FuncDecl) {

	d.findBeginsRecursive(funcDecl.Body, 0)
}

func (d *txLeakDetector) findBeginsRecursive(node ast.Node, depth int) {
	if node == nil {
		return
	}

	ast.Inspect(node, func(n ast.Node) bool {
		switch stmt := n.(type) {
		case *ast.BlockStmt:

			for _, s := range stmt.List {
				d.findBeginsRecursive(s, depth+1)
			}
			return false

		case *ast.IfStmt:

			if stmt.Init != nil {
				d.findBeginsRecursive(stmt.Init, depth)
			}
			d.findBeginsRecursive(stmt.Body, depth+1)
			if stmt.Else != nil {
				d.findBeginsRecursive(stmt.Else, depth+1)
			}
			return false

		case *ast.ForStmt:
			if stmt.Init != nil {
				d.findBeginsRecursive(stmt.Init, depth)
			}
			d.findBeginsRecursive(stmt.Body, depth+1)
			return false

		case *ast.RangeStmt:
			d.findBeginsRecursive(stmt.Body, depth+1)
			return false

		case *ast.AssignStmt:
			d.processAssignmentWithDepth(stmt, depth)
			return true
		}
		return true
	})
}

func (d *txLeakDetector) processAssignmentWithDepth(assignStmt *ast.AssignStmt, depth int) {
	for i, rhs := range assignStmt.Rhs {
		call, ok := rhs.(*ast.CallExpr)
		if !ok {
			continue
		}

		if d.isBeginCall(call) {

			if d.isCallbackMethod(call) {
				continue
			}

			if i < len(assignStmt.Lhs) {
				if ident, ok := assignStmt.Lhs[i].(*ast.Ident); ok {

					if ident.Name == "err" || ident.Name == "_" {
						continue
					}

					varName := ident.Name

					if existingScopes, exists := d.txScopes[varName]; exists {
						for _, existingScope := range existingScopes {
							if existingScope < depth {

								for key, state := range d.txStates {
									if state.VarName == varName && state.Scope == existingScope {
										state.IsShadowed = true
										state.ShadowedBy = assignStmt.Pos()
										_ = key
										break
									}
								}
							}
						}
					}

					d.txScopes[varName] = append(d.txScopes[varName], depth)

					key := d.createTxKey(varName, depth, assignStmt.Pos())
					d.txStates[key] = &txState{
						VarName:  varName,
						BeginPos: assignStmt.Pos(),
						BeginEnd: assignStmt.End(),
						Scope:    depth,
					}
				}
			}
		}
	}
}

func (d *txLeakDetector) createTxKey(varName string, scope int, pos token.Pos) string {

	return fmt.Sprintf("%s_%d_%d", varName, scope, pos)
}

func (d *txLeakDetector) isBeginCall(call *ast.CallExpr) bool {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	return d.beginMethods[sel.Sel.Name]
}

func (d *txLeakDetector) isCallbackMethod(call *ast.CallExpr) bool {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	return d.callbackMethods[sel.Sel.Name]
}

func (d *txLeakDetector) detectCallbackPatterns(funcDecl *ast.FuncDecl) {
	ast.Inspect(funcDecl.Body, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}

		sel, ok := call.Fun.(*ast.SelectorExpr)
		if !ok {
			return true
		}

		if d.callbackMethods[sel.Sel.Name] {

			for _, arg := range call.Args {
				if funcLit, ok := arg.(*ast.FuncLit); ok {

					for _, param := range funcLit.Type.Params.List {
						for _, name := range param.Names {
							d.markAllStatesWithName(name.Name, func(s *txState) {
								s.IsCallback = true
							})
						}
					}
				}
			}
		}

		return true
	})
}

func (d *txLeakDetector) markAllStatesWithName(varName string, fn func(*txState)) {
	for _, state := range d.txStates {
		if state.VarName == varName {
			fn(state)
		}
	}
}

func (d *txLeakDetector) trackCommitRollback(funcDecl *ast.FuncDecl) {
	ast.Inspect(funcDecl.Body, func(n ast.Node) bool {
		switch node := n.(type) {
		case *ast.GoStmt:

			return false

		case *ast.DeferStmt:

			d.checkDeferStatement(node)
			return true

		case *ast.CallExpr:

			d.checkCommitRollbackCall(node, false)
			return true
		}
		return true
	})
}

func (d *txLeakDetector) checkDeferStatement(deferStmt *ast.DeferStmt) {
	call := deferStmt.Call

	d.checkCommitRollbackCall(call, true)

	if funcLit, ok := call.Fun.(*ast.FuncLit); ok {
		d.checkDeferredClosure(funcLit)
	}

	d.checkDeferredFunctionCall(call)
}

func (d *txLeakDetector) checkDeferredFunctionCall(call *ast.CallExpr) {

	for _, arg := range call.Args {
		switch a := arg.(type) {
		case *ast.Ident:

			d.markAllStatesWithName(a.Name, func(s *txState) {
				s.HasDefer = true

			})
		case *ast.UnaryExpr:

			if ident, ok := a.X.(*ast.Ident); ok {
				d.markAllStatesWithName(ident.Name, func(s *txState) {
					s.HasDefer = true
				})
			}
		}
	}
}

func (d *txLeakDetector) checkDeferredClosure(funcLit *ast.FuncLit) {
	ast.Inspect(funcLit.Body, func(n ast.Node) bool {
		if call, ok := n.(*ast.CallExpr); ok {
			d.checkCommitRollbackCall(call, true)
		}
		return true
	})
}

func (d *txLeakDetector) checkCommitRollbackCall(call *ast.CallExpr, inDefer bool) {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return
	}

	methodName := sel.Sel.Name

	var varName string
	if ident, ok := sel.X.(*ast.Ident); ok {
		varName = ident.Name
	}

	if varName == "" {
		return
	}

	d.markAllStatesWithName(varName, func(state *txState) {
		if d.commitMethods[methodName] {
			state.HasCommit = true

			if inDefer {
				state.HasDeferredCommit = true
			}
		}

		if d.rollbackMethods[methodName] {
			state.HasRollback = true
			if inDefer {
				state.HasDefer = true
			}
		}
	})
}

func (d *txLeakDetector) checkReturnStatements(funcDecl *ast.FuncDecl) {
	ast.Inspect(funcDecl.Body, func(n ast.Node) bool {
		retStmt, ok := n.(*ast.ReturnStmt)
		if !ok {
			return true
		}

		for _, result := range retStmt.Results {
			switch r := result.(type) {
			case *ast.Ident:
				d.markAllStatesWithName(r.Name, func(s *txState) {
					s.IsReturned = true
				})
			case *ast.UnaryExpr:

				if ident, ok := r.X.(*ast.Ident); ok {
					d.markAllStatesWithName(ident.Name, func(s *txState) {
						s.IsReturned = true
					})
				}
			case *ast.FuncLit:

				d.checkClosureCaptures(r)
			}
		}
		return true
	})
}

func (d *txLeakDetector) checkClosureCaptures(funcLit *ast.FuncLit) {
	ast.Inspect(funcLit.Body, func(inner ast.Node) bool {
		if ident, ok := inner.(*ast.Ident); ok {
			d.markAllStatesWithName(ident.Name, func(s *txState) {
				s.IsReturnedInClosure = true
			})
		}
		return true
	})
}

func (d *txLeakDetector) checkFunctionParameters(funcDecl *ast.FuncDecl) {
	ast.Inspect(funcDecl.Body, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}

		if sel, ok := call.Fun.(*ast.SelectorExpr); ok {
			if d.commitMethods[sel.Sel.Name] || d.rollbackMethods[sel.Sel.Name] {
				return true
			}
		}

		for _, arg := range call.Args {
			switch a := arg.(type) {
			case *ast.Ident:
				d.markAllStatesWithName(a.Name, func(s *txState) {
					s.IsPassedToFunc = true
				})
			case *ast.UnaryExpr:
				if ident, ok := a.X.(*ast.Ident); ok {
					d.markAllStatesWithName(ident.Name, func(s *txState) {
						s.IsPassedToFunc = true
					})
				}
			}
		}
		return true
	})
}

func (d *txLeakDetector) checkStructFieldStorage(funcDecl *ast.FuncDecl) {
	ast.Inspect(funcDecl.Body, func(n ast.Node) bool {
		assignStmt, ok := n.(*ast.AssignStmt)
		if !ok {
			return true
		}

		for i, lhs := range assignStmt.Lhs {

			if sel, ok := lhs.(*ast.SelectorExpr); ok {
				_ = sel
				if i < len(assignStmt.Rhs) {
					if ident, ok := assignStmt.Rhs[i].(*ast.Ident); ok {
						d.markAllStatesWithName(ident.Name, func(s *txState) {
							s.IsStoredInStruct = true
						})
					}
				}
			}

			if indexExpr, ok := lhs.(*ast.IndexExpr); ok {
				_ = indexExpr
				if i < len(assignStmt.Rhs) {
					if ident, ok := assignStmt.Rhs[i].(*ast.Ident); ok {
						d.markAllStatesWithName(ident.Name, func(s *txState) {
							s.IsStoredInCollection = true
						})
					}
				}
			}
		}

		for _, rhs := range assignStmt.Rhs {
			if call, ok := rhs.(*ast.CallExpr); ok {
				if ident, ok := call.Fun.(*ast.Ident); ok && ident.Name == "append" {

					for j := 1; j < len(call.Args); j++ {
						if argIdent, ok := call.Args[j].(*ast.Ident); ok {
							d.markAllStatesWithName(argIdent.Name, func(s *txState) {
								s.IsStoredInCollection = true
							})
						}
					}
				}
			}
		}

		return true
	})
}

func (d *txLeakDetector) checkChannelSend(funcDecl *ast.FuncDecl) {
	ast.Inspect(funcDecl.Body, func(n ast.Node) bool {
		sendStmt, ok := n.(*ast.SendStmt)
		if !ok {
			return true
		}

		if ident, ok := sendStmt.Value.(*ast.Ident); ok {
			d.markAllStatesWithName(ident.Name, func(s *txState) {
				s.IsSentToChannel = true
			})
		}

		if unary, ok := sendStmt.Value.(*ast.UnaryExpr); ok {
			if ident, ok := unary.X.(*ast.Ident); ok {
				d.markAllStatesWithName(ident.Name, func(s *txState) {
					s.IsSentToChannel = true
				})
			}
		}

		return true
	})
}

func (d *txLeakDetector) checkGoroutineCaptures(funcDecl *ast.FuncDecl) {
	ast.Inspect(funcDecl.Body, func(n ast.Node) bool {
		goStmt, ok := n.(*ast.GoStmt)
		if !ok {
			return true
		}

		ast.Inspect(goStmt.Call, func(inner ast.Node) bool {
			if ident, ok := inner.(*ast.Ident); ok {
				d.markAllStatesWithName(ident.Name, func(s *txState) {
					s.IsCapturedByGoroutine = true
				})
			}
			return true
		})

		return true
	})
}

func (d *txLeakDetector) checkPanicPaths(funcDecl *ast.FuncDecl) {
	hasPanic := false
	ast.Inspect(funcDecl.Body, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}

		if ident, ok := call.Fun.(*ast.Ident); ok {
			if ident.Name == "panic" {
				hasPanic = true
			}
		}
		return true
	})

	if hasPanic {
		for _, state := range d.txStates {
			if !state.HasDefer {
				state.HasPanicPath = true
			}
		}
	}
}

func (d *txLeakDetector) checkEarlyReturns(funcDecl *ast.FuncDecl) {

	txPositions := make(map[string]token.Pos)
	for name, state := range d.txStates {
		txPositions[name] = state.BeginPos
	}

	var returnPositions []token.Pos
	var commitPositions []token.Pos

	ast.Inspect(funcDecl.Body, func(n ast.Node) bool {
		switch node := n.(type) {
		case *ast.ReturnStmt:
			returnPositions = append(returnPositions, node.Pos())
		case *ast.CallExpr:
			if sel, ok := node.Fun.(*ast.SelectorExpr); ok {
				if d.commitMethods[sel.Sel.Name] {
					commitPositions = append(commitPositions, node.Pos())
				}
			}
		}
		return true
	})

	for _, state := range d.txStates {
		if state.HasDefer {
			continue
		}

		for _, retPos := range returnPositions {

			hasCommitBefore := false
			for _, commitPos := range commitPositions {
				if commitPos < retPos {
					hasCommitBefore = true
					break
				}
			}
			if retPos > state.BeginPos && !hasCommitBefore {
				state.HasEarlyReturn = true
				break
			}
		}
	}
}

func (d *txLeakDetector) checkSwitchCaseCommits(funcDecl *ast.FuncDecl) {
	ast.Inspect(funcDecl.Body, func(n ast.Node) bool {
		switchStmt, ok := n.(*ast.SwitchStmt)
		if !ok {
			return true
		}

		casesWithCommit := 0
		totalCases := 0
		hasDefault := false

		for _, stmt := range switchStmt.Body.List {
			caseClause, ok := stmt.(*ast.CaseClause)
			if !ok {
				continue
			}
			totalCases++

			if caseClause.List == nil {
				hasDefault = true
			}

			hasCommitInCase := false
			ast.Inspect(caseClause, func(inner ast.Node) bool {
				if call, ok := inner.(*ast.CallExpr); ok {
					if sel, ok := call.Fun.(*ast.SelectorExpr); ok {
						if d.commitMethods[sel.Sel.Name] {
							hasCommitInCase = true
						}
					}
				}
				return true
			})

			if hasCommitInCase {
				casesWithCommit++
			}
		}

		if casesWithCommit > 0 && (casesWithCommit < totalCases || !hasDefault) {
			for _, state := range d.txStates {
				if state.HasCommit && !state.HasDefer {
					state.CommitInSwitch = true
				}
			}
		}

		return true
	})
}

func (d *txLeakDetector) checkSelectCaseCommits(funcDecl *ast.FuncDecl) {
	ast.Inspect(funcDecl.Body, func(n ast.Node) bool {
		selectStmt, ok := n.(*ast.SelectStmt)
		if !ok {
			return true
		}

		casesWithCommit := 0
		totalCases := 0
		hasDefault := false

		for _, stmt := range selectStmt.Body.List {
			commClause, ok := stmt.(*ast.CommClause)
			if !ok {
				continue
			}
			totalCases++

			if commClause.Comm == nil {
				hasDefault = true
			}

			hasCommitInCase := false
			for _, bodyStmt := range commClause.Body {
				ast.Inspect(bodyStmt, func(inner ast.Node) bool {
					if call, ok := inner.(*ast.CallExpr); ok {
						if sel, ok := call.Fun.(*ast.SelectorExpr); ok {
							if d.commitMethods[sel.Sel.Name] {
								hasCommitInCase = true
							}
						}
					}
					return true
				})
			}

			if hasCommitInCase {
				casesWithCommit++
			}
		}

		if casesWithCommit > 0 && (casesWithCommit < totalCases || !hasDefault) {
			for _, state := range d.txStates {
				if state.HasCommit && !state.HasDefer {
					state.CommitInSelect = true
				}
			}
		}

		return true
	})
}

func (d *txLeakDetector) checkFatalPaths(funcDecl *ast.FuncDecl) {
	hasFatal := false
	ast.Inspect(funcDecl.Body, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}

		if sel, ok := call.Fun.(*ast.SelectorExpr); ok {
			if ident, ok := sel.X.(*ast.Ident); ok {

				if (ident.Name == "os" && sel.Sel.Name == "Exit") ||
					(ident.Name == "log" && strings.HasPrefix(sel.Sel.Name, "Fatal")) {
					hasFatal = true
				}
			}
		}

		return true
	})

	if hasFatal {
		for _, state := range d.txStates {
			if !state.HasDefer {
				state.HasFatalPath = true
			}
		}
	}
}

func (d *txLeakDetector) checkLoopCommits(funcDecl *ast.FuncDecl) {
	ast.Inspect(funcDecl.Body, func(n ast.Node) bool {
		var loopBody *ast.BlockStmt

		switch stmt := n.(type) {
		case *ast.ForStmt:
			loopBody = stmt.Body
		case *ast.RangeStmt:
			loopBody = stmt.Body
		default:
			return true
		}

		if loopBody == nil {
			return true
		}

		hasCommitInLoop := false
		ast.Inspect(loopBody, func(inner ast.Node) bool {
			if call, ok := inner.(*ast.CallExpr); ok {
				if sel, ok := call.Fun.(*ast.SelectorExpr); ok {
					if d.commitMethods[sel.Sel.Name] {
						hasCommitInLoop = true
					}
				}
			}
			return true
		})

		if hasCommitInLoop {
			for _, state := range d.txStates {
				if state.HasCommit && !state.HasDefer {
					state.CommitInLoop = true
				}
			}
		}

		return true
	})
}

func (d *txLeakDetector) checkVariableReassignment(funcDecl *ast.FuncDecl) {

	beginCounts := make(map[string]int)

	ast.Inspect(funcDecl.Body, func(n ast.Node) bool {
		assignStmt, ok := n.(*ast.AssignStmt)
		if !ok {
			return true
		}

		for i, rhs := range assignStmt.Rhs {
			call, ok := rhs.(*ast.CallExpr)
			if !ok {
				continue
			}

			if d.isBeginCall(call) {
				if i < len(assignStmt.Lhs) {
					if ident, ok := assignStmt.Lhs[i].(*ast.Ident); ok {
						if ident.Name != "err" && ident.Name != "_" {
							beginCounts[ident.Name]++
						}
					}
				}
			}
		}
		return true
	})

	for varName, count := range beginCounts {
		if count > 1 {
			d.markAllStatesWithName(varName, func(s *txState) {
				s.IsReassigned = true
			})
		}
	}
}

func (d *txLeakDetector) checkCommitErrorIgnored(funcDecl *ast.FuncDecl) {
	ast.Inspect(funcDecl.Body, func(n ast.Node) bool {
		assignStmt, ok := n.(*ast.AssignStmt)
		if !ok {
			return true
		}

		for i, rhs := range assignStmt.Rhs {
			call, ok := rhs.(*ast.CallExpr)
			if !ok {
				continue
			}

			sel, ok := call.Fun.(*ast.SelectorExpr)
			if !ok {
				continue
			}

			if d.commitMethods[sel.Sel.Name] {

				if len(assignStmt.Lhs) == 1 {
					if ident, ok := assignStmt.Lhs[0].(*ast.Ident); ok && ident.Name == "_" {
						if varIdent, ok := sel.X.(*ast.Ident); ok {
							d.markAllStatesWithName(varIdent.Name, func(s *txState) {
								s.CommitErrorIgnored = true
							})
						}
					}
				}

				if len(assignStmt.Lhs) > i+1 {
					if ident, ok := assignStmt.Lhs[i+1].(*ast.Ident); ok && ident.Name == "_" {
						if varIdent, ok := sel.X.(*ast.Ident); ok {
							d.markAllStatesWithName(varIdent.Name, func(s *txState) {
								s.CommitErrorIgnored = true
							})
						}
					}
				}
			}
		}
		return true
	})
}

func (d *txLeakDetector) checkRollbackErrorIgnored(funcDecl *ast.FuncDecl) {
	ast.Inspect(funcDecl.Body, func(n ast.Node) bool {
		assignStmt, ok := n.(*ast.AssignStmt)
		if !ok {
			return true
		}

		for i, rhs := range assignStmt.Rhs {
			call, ok := rhs.(*ast.CallExpr)
			if !ok {
				continue
			}

			sel, ok := call.Fun.(*ast.SelectorExpr)
			if !ok {
				continue
			}

			if d.rollbackMethods[sel.Sel.Name] {

				if len(assignStmt.Lhs) == 1 {
					if ident, ok := assignStmt.Lhs[0].(*ast.Ident); ok && ident.Name == "_" {
						if varIdent, ok := sel.X.(*ast.Ident); ok {
							d.markAllStatesWithName(varIdent.Name, func(s *txState) {
								s.RollbackErrorIgnored = true
							})
						}
					}
				}

				if len(assignStmt.Lhs) > i+1 {
					if ident, ok := assignStmt.Lhs[i+1].(*ast.Ident); ok && ident.Name == "_" {
						if varIdent, ok := sel.X.(*ast.Ident); ok {
							d.markAllStatesWithName(varIdent.Name, func(s *txState) {
								s.RollbackErrorIgnored = true
							})
						}
					}
				}
			}
		}
		return true
	})
}

func (d *txLeakDetector) checkDeferInLoop(funcDecl *ast.FuncDecl) {

	var processNode func(n ast.Node, loopDepth int)
	processNode = func(n ast.Node, loopDepth int) {
		if n == nil {
			return
		}

		switch node := n.(type) {
		case *ast.ForStmt:

			if node.Body != nil {
				for _, stmt := range node.Body.List {
					processNode(stmt, loopDepth+1)
				}
			}
		case *ast.RangeStmt:

			if node.Body != nil {
				for _, stmt := range node.Body.List {
					processNode(stmt, loopDepth+1)
				}
			}
		case *ast.DeferStmt:
			if loopDepth > 0 {

				call := node.Call
				if sel, ok := call.Fun.(*ast.SelectorExpr); ok {
					if d.rollbackMethods[sel.Sel.Name] || d.commitMethods[sel.Sel.Name] {
						if ident, ok := sel.X.(*ast.Ident); ok {
							d.markAllStatesWithName(ident.Name, func(s *txState) {
								s.HasDeferInLoop = true
							})
						}
					}
				}

				if funcLit, ok := call.Fun.(*ast.FuncLit); ok {
					ast.Inspect(funcLit.Body, func(inner ast.Node) bool {
						if innerCall, ok := inner.(*ast.CallExpr); ok {
							if sel, ok := innerCall.Fun.(*ast.SelectorExpr); ok {
								if d.rollbackMethods[sel.Sel.Name] || d.commitMethods[sel.Sel.Name] {
									if ident, ok := sel.X.(*ast.Ident); ok {
										d.markAllStatesWithName(ident.Name, func(s *txState) {
											s.HasDeferInLoop = true
										})
									}
								}
							}
						}
						return true
					})
				}
			}
		case *ast.BlockStmt:
			for _, stmt := range node.List {
				processNode(stmt, loopDepth)
			}
		case *ast.IfStmt:
			if node.Init != nil {
				processNode(node.Init, loopDepth)
			}
			processNode(node.Body, loopDepth)
			if node.Else != nil {
				processNode(node.Else, loopDepth)
			}
		case *ast.SwitchStmt:
			processNode(node.Body, loopDepth)
		case *ast.TypeSwitchStmt:
			processNode(node.Body, loopDepth)
		case *ast.SelectStmt:
			processNode(node.Body, loopDepth)
		case *ast.CaseClause:
			for _, stmt := range node.Body {
				processNode(stmt, loopDepth)
			}
		case *ast.CommClause:
			for _, stmt := range node.Body {
				processNode(stmt, loopDepth)
			}
		}
	}

	if funcDecl.Body != nil {
		for _, stmt := range funcDecl.Body.List {
			processNode(stmt, 0)
		}
	}
}

func (d *txLeakDetector) checkConditionalCommits(funcDecl *ast.FuncDecl) {
	ast.Inspect(funcDecl.Body, func(n ast.Node) bool {
		ifStmt, ok := n.(*ast.IfStmt)
		if !ok {
			return true
		}

		hasCommitInIf := false
		ast.Inspect(ifStmt.Body, func(inner ast.Node) bool {
			if call, ok := inner.(*ast.CallExpr); ok {
				if sel, ok := call.Fun.(*ast.SelectorExpr); ok {
					if d.commitMethods[sel.Sel.Name] {
						hasCommitInIf = true
					}
				}
			}
			return true
		})

		hasCommitInElse := false
		if ifStmt.Else != nil {
			ast.Inspect(ifStmt.Else, func(inner ast.Node) bool {
				if call, ok := inner.(*ast.CallExpr); ok {
					if sel, ok := call.Fun.(*ast.SelectorExpr); ok {
						if d.commitMethods[sel.Sel.Name] {
							hasCommitInElse = true
						}
					}
				}
				return true
			})
		}

		if hasCommitInIf != hasCommitInElse {
			for _, state := range d.txStates {
				if state.HasCommit && !state.HasDefer {
					state.CommitInConditional = true
				}
			}
		}

		return true
	})
}

func (d *txLeakDetector) generateViolations() []txLeakViolation {
	var violations []txLeakViolation

	for _, state := range d.txStates {

		if state.IsReturned {
			continue
		}

		if state.IsReturnedInClosure {
			continue
		}

		if state.IsSentToChannel {
			continue
		}

		if state.IsCallback {
			continue
		}

		if state.IsPassedToFunc && state.HasDefer {
			continue
		}

		if state.IsStoredInStruct && state.HasDefer {
			continue
		}

		if state.IsStoredInCollection && state.HasDefer {
			continue
		}

		if state.IsShadowed {
			violations = append(violations, txLeakViolation{
				Pos:           state.BeginPos,
				End:           state.BeginEnd,
				Message:       "transaction " + state.VarName + " is shadowed by another transaction in inner scope",
				Severity:      txLeakSeverityHigh,
				ViolationType: "shadowed_transaction",
				TxVarName:     state.VarName,
				Suggestion:    "Use different variable names for nested transactions to avoid shadowing",
			})
			continue
		}

		if state.IsCapturedByGoroutine && !state.HasDefer {
			violations = append(violations, txLeakViolation{
				Pos:           state.BeginPos,
				End:           state.BeginEnd,
				Message:       "transaction " + state.VarName + " is captured by goroutine without defer",
				Severity:      txLeakSeverityHigh,
				ViolationType: "goroutine_capture",
				TxVarName:     state.VarName,
				Suggestion:    "Ensure transaction is properly handled in goroutine with defer Rollback()",
			})
			continue
		}

		if state.HasPanicPath && !state.HasDefer {
			violations = append(violations, txLeakViolation{
				Pos:           state.BeginPos,
				End:           state.BeginEnd,
				Message:       "transaction " + state.VarName + " may leak if panic() is called",
				Severity:      txLeakSeverityMedium,
				ViolationType: "panic_without_defer",
				TxVarName:     state.VarName,
				Suggestion:    "Add defer " + state.VarName + ".Rollback() to handle panic scenarios",
			})
		}

		if state.CommitInConditional && !state.HasDefer {
			violations = append(violations, txLeakViolation{
				Pos:           state.BeginPos,
				End:           state.BeginEnd,
				Message:       "transaction " + state.VarName + " Commit() is inside conditional - may not execute",
				Severity:      txLeakSeverityMedium,
				ViolationType: "conditional_commit",
				TxVarName:     state.VarName,
				Suggestion:    "Ensure Commit() is called on all success paths or use defer pattern",
			})
		}

		if state.CommitInSwitch && !state.HasDefer {
			violations = append(violations, txLeakViolation{
				Pos:           state.BeginPos,
				End:           state.BeginEnd,
				Message:       "transaction " + state.VarName + " Commit() is inside switch/case - may not execute in all cases",
				Severity:      txLeakSeverityMedium,
				ViolationType: "commit_in_switch",
				TxVarName:     state.VarName,
				Suggestion:    "Ensure Commit() is called in all switch cases or use defer pattern",
			})
		}

		if state.CommitInSelect && !state.HasDefer {
			violations = append(violations, txLeakViolation{
				Pos:           state.BeginPos,
				End:           state.BeginEnd,
				Message:       "transaction " + state.VarName + " Commit() is inside select/case - may not execute in all cases",
				Severity:      txLeakSeverityMedium,
				ViolationType: "commit_in_select",
				TxVarName:     state.VarName,
				Suggestion:    "Ensure Commit() is called in all select cases or use defer pattern",
			})
		}

		if state.HasFatalPath && !state.HasDefer {
			violations = append(violations, txLeakViolation{
				Pos:           state.BeginPos,
				End:           state.BeginEnd,
				Message:       "transaction " + state.VarName + " may leak if os.Exit() or log.Fatal() is called",
				Severity:      txLeakSeverityHigh,
				ViolationType: "fatal_without_defer",
				TxVarName:     state.VarName,
				Suggestion:    "Add defer " + state.VarName + ".Rollback() to handle fatal exit scenarios (note: defers don't run on os.Exit)",
			})
		}

		if state.CommitInLoop && !state.HasDefer {
			violations = append(violations, txLeakViolation{
				Pos:           state.BeginPos,
				End:           state.BeginEnd,
				Message:       "transaction " + state.VarName + " Commit() is inside loop - may not execute if loop doesn't iterate",
				Severity:      txLeakSeverityMedium,
				ViolationType: "commit_in_loop",
				TxVarName:     state.VarName,
				Suggestion:    "Move Commit() outside loop or ensure loop always iterates at least once",
			})
		}

		if state.IsReassigned {
			violations = append(violations, txLeakViolation{
				Pos:           state.BeginPos,
				End:           state.BeginEnd,
				Message:       "transaction variable " + state.VarName + " is reassigned - previous transaction may leak",
				Severity:      txLeakSeverityHigh,
				ViolationType: "variable_reassignment",
				TxVarName:     state.VarName,
				Suggestion:    "Commit or Rollback the first transaction before starting a new one, or use different variable names",
			})
		}

		if state.CommitErrorIgnored {
			violations = append(violations, txLeakViolation{
				Pos:           state.BeginPos,
				End:           state.BeginEnd,
				Message:       "transaction " + state.VarName + " Commit() error is ignored with blank identifier",
				Severity:      txLeakSeverityLow,
				ViolationType: "commit_error_ignored",
				TxVarName:     state.VarName,
				Suggestion:    "Handle the Commit() error - if it fails, the transaction is rolled back automatically",
			})
		}

		if state.HasDeferredCommit {
			violations = append(violations, txLeakViolation{
				Pos:           state.BeginPos,
				End:           state.BeginEnd,
				Message:       "transaction " + state.VarName + " uses defer Commit() - this is an antipattern",
				Severity:      txLeakSeverityMedium,
				ViolationType: "deferred_commit",
				TxVarName:     state.VarName,
				Suggestion:    "Use defer " + state.VarName + ".Rollback() and explicit Commit() at the end of the function",
			})
		}

		if state.RollbackErrorIgnored {
			violations = append(violations, txLeakViolation{
				Pos:           state.BeginPos,
				End:           state.BeginEnd,
				Message:       "transaction " + state.VarName + " Rollback() error is ignored with blank identifier",
				Severity:      txLeakSeverityLow,
				ViolationType: "rollback_error_ignored",
				TxVarName:     state.VarName,
				Suggestion:    "Consider logging Rollback() errors for debugging - silent failures can hide issues",
			})
		}

		if state.HasDeferInLoop {
			violations = append(violations, txLeakViolation{
				Pos:           state.BeginPos,
				End:           state.BeginEnd,
				Message:       "transaction " + state.VarName + " has defer inside loop - defers pile up until function returns",
				Severity:      txLeakSeverityHigh,
				ViolationType: "defer_in_loop",
				TxVarName:     state.VarName,
				Suggestion:    "Move transaction handling outside loop or use explicit Rollback()/Commit() in each iteration",
			})
		}

		if !state.HasCommit && !state.HasRollback {
			msg := "unclosed transaction: " + state.VarName + " - missing both Commit() and Rollback()"
			if state.IsPassedToFunc {
				msg += " (passed to function - ensure it handles the transaction)"
			}
			if state.IsStoredInStruct {
				msg += " (stored in struct - ensure lifecycle is managed)"
			}

			violations = append(violations, txLeakViolation{
				Pos:           state.BeginPos,
				End:           state.BeginEnd,
				Message:       msg,
				Severity:      txLeakSeverityCritical,
				ViolationType: "no_commit_rollback",
				TxVarName:     state.VarName,
				Suggestion:    "Add defer " + state.VarName + ".Rollback() immediately after Begin(), then call Commit() on success",
			})
			continue
		}

		if state.HasCommit && !state.HasRollback {
			violations = append(violations, txLeakViolation{
				Pos:           state.BeginPos,
				End:           state.BeginEnd,
				Message:       "transaction " + state.VarName + " has Commit() but no Rollback() for error paths",
				Severity:      txLeakSeverityHigh,
				ViolationType: "no_rollback",
				TxVarName:     state.VarName,
				Suggestion:    "Add defer " + state.VarName + ".Rollback() to handle errors - it's safe to call after Commit()",
			})
			continue
		}

		if state.HasRollback && !state.HasCommit {
			violations = append(violations, txLeakViolation{
				Pos:           state.BeginPos,
				End:           state.BeginEnd,
				Message:       "transaction " + state.VarName + " has Rollback() but missing Commit()",
				Severity:      txLeakSeverityMedium,
				ViolationType: "no_commit",
				TxVarName:     state.VarName,
				Suggestion:    "Ensure Commit() is called on success path",
			})
		}

		if state.HasEarlyReturn && !state.HasDefer && state.HasCommit {
			violations = append(violations, txLeakViolation{
				Pos:           state.BeginPos,
				End:           state.BeginEnd,
				Message:       "transaction " + state.VarName + " has early return paths that bypass Commit()",
				Severity:      txLeakSeverityHigh,
				ViolationType: "early_return",
				TxVarName:     state.VarName,
				Suggestion:    "Add defer " + state.VarName + ".Rollback() to handle early returns safely",
			})
		}
	}

	return violations
}

func analyzeTxLeaks(pass *analysis.Pass, file *ast.File) {
	detector := newTxLeakDetector()
	violations := detector.checkTxLeaks(pass, file)

	for _, v := range violations {
		message := "[" + string(v.Severity) + "] " + v.Message
		if v.Suggestion != "" {
			message += "\n  Suggestion: " + v.Suggestion
		}

		pass.Report(analysis.Diagnostic{
			Pos:     v.Pos,
			End:     v.End,
			Message: message,
		})
	}
}

func getTxLeakViolations(pass *analysis.Pass, file *ast.File) []txLeakViolation {
	detector := newTxLeakDetector()
	return detector.checkTxLeaks(pass, file)
}

func detectTxLeaksInAST(fset *token.FileSet, file *ast.File) []txLeakViolation {
	detector := newTxLeakDetector()
	var violations []txLeakViolation

	for _, decl := range file.Decls {
		funcDecl, ok := decl.(*ast.FuncDecl)
		if !ok || funcDecl.Body == nil {
			continue
		}

		if isTestFunction(funcDecl) {
			continue
		}

		if isTestHelperFunction(funcDecl) {
			continue
		}

		violations = append(violations, detector.analyzeFunction(funcDecl)...)
	}

	return violations
}
