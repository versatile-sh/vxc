package unqueryvet

import (
	"go/ast"
	"go/token"
	"strings"

	"golang.org/x/tools/go/analysis"
)

type n1Detector struct {
	loopDepth int

	queryMethods map[string]bool

	ormMethods map[string]bool

	transactionMethods map[string]bool

	functionCallsInLoop map[string]bool

	knownQueryFunctions map[string]bool
}

func newN1Detector() *n1Detector {
	return &n1Detector{
		queryMethods: map[string]bool{

			"Query":           true,
			"QueryRow":        true,
			"Exec":            true,
			"ExecContext":     true,
			"QueryContext":    true,
			"QueryRowContext": true,

			"QueryRowx":         true,
			"Queryx":            true,
			"SelectContext":     true,
			"GetContext":        true,
			"NamedQuery":        true,
			"NamedQueryContext": true,
			"NamedExec":         true,
			"NamedExecContext":  true,

			"Select": true,
			"Get":    true,
			"Find":   true,
			"First":  true,
			"Where":  true,
			"Raw":    true,
		},
		ormMethods: map[string]bool{

			"Preload":     true,
			"Association": true,
			"Related":     true,
			"Model":       true,
			"Table":       true,
			"Joins":       true,
			"InnerJoins":  true,
			"Pluck":       true,
			"Count":       true,
			"Take":        true,
			"Last":        true,
			"Scan":        true,
			"Row":         true,
			"Rows":        true,

			"NewSelect":  true,
			"NewInsert":  true,
			"NewUpdate":  true,
			"NewDelete":  true,
			"Column":     true,
			"ColumnExpr": true,
			"Relation":   true,

			"Only":   true,
			"OnlyX":  true,
			"AllX":   true,
			"FirstX": true,

			"One":     true,
			"OneP":    true,
			"AllP":    true,
			"Exists":  true,
			"ExistsP": true,

			"SendBatch": true,
		},
		transactionMethods: map[string]bool{
			"Begin":            true,
			"BeginTx":          true,
			"BeginTxx":         true,
			"Transaction":      true,
			"WithContext":      true,
			"RunInTransaction": true,
			"Tx":               true,
			"NewTx":            true,
		},
		functionCallsInLoop: make(map[string]bool),
		knownQueryFunctions: make(map[string]bool),
	}
}

type n1Severity string

const (
	n1SeverityCritical n1Severity = "critical"
	n1SeverityHigh     n1Severity = "high"
	n1SeverityMedium   n1Severity = "medium"
	n1SeverityLow      n1Severity = "low"
)

type n1Violation struct {
	Pos          token.Pos
	End          token.Pos
	Message      string
	LoopType     string
	QueryType    string
	Severity     n1Severity
	Suggestion   string
	IsIndirect   bool
	FunctionName string
}

func (d *n1Detector) checkN1Queries(pass *analysis.Pass, file *ast.File) []n1Violation {
	var violations []n1Violation

	ast.Inspect(file, func(n ast.Node) bool {
		switch node := n.(type) {
		case *ast.ForStmt:

			d.loopDepth++
			defer func() { d.loopDepth-- }()

			if node.Body != nil {
				violations = append(violations, d.checkBlockForQueries(pass, node.Body, "for")...)
			}
			return true

		case *ast.RangeStmt:

			d.loopDepth++
			defer func() { d.loopDepth-- }()

			if node.Body != nil {
				violations = append(violations, d.checkBlockForQueries(pass, node.Body, "range")...)
			}
			return true
		}
		return true
	})

	return violations
}

func (d *n1Detector) checkBlockForQueries(pass *analysis.Pass, block *ast.BlockStmt, loopType string) []n1Violation {
	var violations []n1Violation

	ast.Inspect(block, func(n ast.Node) bool {

		switch n.(type) {
		case *ast.ForStmt, *ast.RangeStmt:
			return false
		}

		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}

		methodName := d.getMethodName(call)
		if methodName == "" {
			return true
		}

		if d.queryMethods[methodName] {
			if v := d.checkDirectQueryCall(call, methodName, loopType); v != nil {
				violations = append(violations, *v)
			}
			return true
		}

		if d.ormMethods[methodName] {
			if v := d.checkORMMethodCall(call, methodName, loopType); v != nil {
				violations = append(violations, *v)
			}
			return true
		}

		if d.transactionMethods[methodName] {
			violations = append(violations, n1Violation{
				Pos:        call.Pos(),
				End:        call.End(),
				Message:    "transaction started inside loop - consider batching operations",
				LoopType:   loopType,
				QueryType:  methodName,
				Severity:   n1SeverityMedium,
				Suggestion: "Move transaction outside the loop and batch operations, or use a single transaction for all iterations",
			})
			return true
		}

		if v := d.checkIndirectQueryCall(call, methodName, loopType); v != nil {
			violations = append(violations, *v)
		}

		return true
	})

	return violations
}

func (d *n1Detector) checkDirectQueryCall(call *ast.CallExpr, methodName, loopType string) *n1Violation {

	hasSQLKeyword := false
	for _, arg := range call.Args {
		if lit, ok := arg.(*ast.BasicLit); ok {
			if lit.Kind == token.STRING {
				value := strings.ToUpper(lit.Value)
				if strings.Contains(value, "SELECT") || strings.Contains(value, "INSERT") ||
					strings.Contains(value, "UPDATE") || strings.Contains(value, "DELETE") {
					hasSQLKeyword = true
					break
				}
			}
		}
	}

	if !hasSQLKeyword {
		hasSQLKeyword = d.mightBeQueryCall(call)
	}

	if hasSQLKeyword {
		return &n1Violation{
			Pos:        call.Pos(),
			End:        call.End(),
			Message:    n1Message(methodName, loopType),
			LoopType:   loopType,
			QueryType:  methodName,
			Severity:   n1SeverityCritical,
			Suggestion: n1Suggestion(loopType),
		}
	}

	return nil
}

func (d *n1Detector) checkORMMethodCall(call *ast.CallExpr, methodName, loopType string) *n1Violation {

	suspiciousMethods := map[string]bool{
		"Preload":     true,
		"Association": true,
		"Related":     true,
		"Relation":    true,
	}

	if suspiciousMethods[methodName] {
		return &n1Violation{
			Pos:        call.Pos(),
			End:        call.End(),
			Message:    "ORM relation loading inside loop: " + methodName + "() - this causes N+1 queries",
			LoopType:   loopType,
			QueryType:  methodName,
			Severity:   n1SeverityHigh,
			Suggestion: "Use eager loading (Preload) before the loop, or fetch all related data in a single query with JOIN",
		}
	}

	executionMethods := map[string]bool{
		"Find": true, "First": true, "Take": true, "Last": true,
		"One": true, "All": true, "Only": true, "Scan": true,
	}

	if executionMethods[methodName] && d.mightBeQueryCall(call) {
		return &n1Violation{
			Pos:        call.Pos(),
			End:        call.End(),
			Message:    "ORM query execution inside loop: " + methodName + "() - potential N+1 problem",
			LoopType:   loopType,
			QueryType:  methodName,
			Severity:   n1SeverityHigh,
			Suggestion: "Collect IDs first, then use WHERE IN clause or batch loading",
		}
	}

	return nil
}

func (d *n1Detector) checkIndirectQueryCall(call *ast.CallExpr, methodName, loopType string) *n1Violation {

	lowerName := strings.ToLower(methodName)
	suspiciousPatterns := []string{
		"get", "fetch", "find", "load", "query", "select",
		"retrieve", "lookup", "read", "search",
	}

	for _, pattern := range suspiciousPatterns {
		if strings.Contains(lowerName, pattern) {

			if d.isRepositoryCall(call) {
				return &n1Violation{
					Pos:          call.Pos(),
					End:          call.End(),
					Message:      "potential N+1: function " + methodName + "() called inside loop may execute database query",
					LoopType:     loopType,
					QueryType:    methodName,
					Severity:     n1SeverityMedium,
					Suggestion:   "Review this function - if it executes a query, consider batch loading or caching",
					IsIndirect:   true,
					FunctionName: methodName,
				}
			}
		}
	}

	return nil
}

func (d *n1Detector) isRepositoryCall(call *ast.CallExpr) bool {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return false
	}

	if ident, ok := sel.X.(*ast.Ident); ok {
		name := strings.ToLower(ident.Name)
		repositoryPatterns := []string{
			"repo", "repository", "store", "dao", "service",
			"handler", "manager", "provider", "client",
		}
		for _, pattern := range repositoryPatterns {
			if strings.Contains(name, pattern) {
				return true
			}
		}
	}

	return false
}

func n1Suggestion(loopType string) string {
	switch loopType {
	case "range":
		return "Collect all IDs before the loop, then use a single query with IN clause:\n" +
			"  ids := make([]int, 0, len(items))\n" +
			"  for _, item := range items { ids = append(ids, item.ID) }\n" +
			"  db.Query(\"SELECT * FROM table WHERE id IN (?)\", ids)"
	case "for":
		return "Consider using batch query with IN clause or JOIN instead of querying in each iteration"
	default:
		return "Refactor to execute a single batch query instead of multiple queries in loop"
	}
}

func (d *n1Detector) getMethodName(call *ast.CallExpr) string {
	switch fun := call.Fun.(type) {
	case *ast.SelectorExpr:
		return fun.Sel.Name
	case *ast.Ident:
		return fun.Name
	}
	return ""
}

func (d *n1Detector) mightBeQueryCall(call *ast.CallExpr) bool {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return false
	}

	if ident, ok := sel.X.(*ast.Ident); ok {
		name := strings.ToLower(ident.Name)
		return name == "db" || name == "conn" || name == "tx" ||
			strings.Contains(name, "database") ||
			strings.Contains(name, "repo") ||
			strings.Contains(name, "store")
	}

	return false
}

func n1Message(methodName, loopType string) string {
	suggestion := ""
	switch loopType {
	case "range":
		suggestion = "Consider using a batch query with IN clause or JOIN"
	case "for":
		suggestion = "Consider collecting IDs first, then executing a single query with IN clause"
	}

	return "potential N+1 query: " + methodName + "() called inside loop - " + suggestion
}

func analyzeN1(pass *analysis.Pass, file *ast.File) {
	detector := newN1Detector()
	violations := detector.checkN1Queries(pass, file)

	for _, v := range violations {
		message := v.Message
		if v.Suggestion != "" {
			message += "\n  Suggestion: " + v.Suggestion
		}
		if v.Severity != "" {
			message = "[" + string(v.Severity) + "] " + message
		}

		pass.Report(analysis.Diagnostic{
			Pos:     v.Pos,
			End:     v.End,
			Message: message,
		})
	}
}

func getN1Violations(pass *analysis.Pass, file *ast.File) []n1Violation {
	detector := newN1Detector()
	return detector.checkN1Queries(pass, file)
}

func (d *n1Detector) checkN1QueriesNoPass(file *ast.File) []n1Violation {
	return detectN1InAST(nil, file)
}

func detectN1InAST(fset *token.FileSet, file *ast.File) []n1Violation {
	detector := newN1Detector()
	var violations []n1Violation

	ast.Inspect(file, func(n ast.Node) bool {
		switch node := n.(type) {
		case *ast.ForStmt:
			detector.loopDepth++
			defer func() { detector.loopDepth-- }()

			if node.Body != nil {
				violations = append(violations, detector.checkBlockForQueriesNoPass(node.Body, "for")...)
			}
			return true

		case *ast.RangeStmt:
			detector.loopDepth++
			defer func() { detector.loopDepth-- }()

			if node.Body != nil {
				violations = append(violations, detector.checkBlockForQueriesNoPass(node.Body, "range")...)
			}
			return true
		}
		return true
	})

	return violations
}

func (d *n1Detector) checkBlockForQueriesNoPass(block *ast.BlockStmt, loopType string) []n1Violation {
	var violations []n1Violation

	ast.Inspect(block, func(n ast.Node) bool {
		switch n.(type) {
		case *ast.ForStmt, *ast.RangeStmt:
			return false
		}

		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}

		methodName := d.getMethodName(call)
		if methodName == "" {
			return true
		}

		if d.queryMethods[methodName] {
			if v := d.checkDirectQueryCall(call, methodName, loopType); v != nil {
				violations = append(violations, *v)
			}
			return true
		}

		if d.ormMethods[methodName] {
			if v := d.checkORMMethodCall(call, methodName, loopType); v != nil {
				violations = append(violations, *v)
			}
			return true
		}

		if d.transactionMethods[methodName] {
			violations = append(violations, n1Violation{
				Pos:        call.Pos(),
				End:        call.End(),
				Message:    "transaction started inside loop - consider batching operations",
				LoopType:   loopType,
				QueryType:  methodName,
				Severity:   n1SeverityMedium,
				Suggestion: "Move transaction outside the loop and batch operations, or use a single transaction for all iterations",
			})
			return true
		}

		if v := d.checkIndirectQueryCall(call, methodName, loopType); v != nil {
			violations = append(violations, *v)
		}

		return true
	})

	return violations
}
