package unqueryvet

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"regexp"
	"strings"

	"golang.org/x/tools/go/analysis"
)

type sQLISeverity string

const (
	sqliSeverityCritical sQLISeverity = "critical"
	sqliSeverityHigh     sQLISeverity = "high"
	sqliSeverityMedium   sQLISeverity = "medium"
	sqliSeverityLow      sQLISeverity = "low"
)

type sQLInjectionScanner struct {
	dangerousFuncs map[string]map[string]bool

	queryFuncs map[string]bool

	ormQueryMethods map[string]bool

	taintedVariables map[string]bool

	userInputPatterns []string

	httpInputFuncs map[string]map[string]bool

	pass *analysis.Pass
}

type sQLInjectionViolation struct {
	Pos        token.Pos
	End        token.Pos
	Message    string
	Severity   sQLISeverity
	VulnType   string
	Suggestion string
	CodeFix    string
}

func newSQLInjectionScanner() *sQLInjectionScanner {
	return &sQLInjectionScanner{
		dangerousFuncs: map[string]map[string]bool{
			"fmt": {
				"Sprintf": true,
				"Fprintf": true,
				"Printf":  true,
				"Errorf":  true,
				"Sscanf":  true,
			},
			"strings": {
				"Join":       true,
				"Replace":    true,
				"ReplaceAll": true,
				"Builder":    true,
			},
			"strconv": {
				"Itoa":      true,
				"FormatInt": true,
			},
		},
		queryFuncs: map[string]bool{

			"Query":           true,
			"QueryRow":        true,
			"Exec":            true,
			"ExecContext":     true,
			"QueryContext":    true,
			"QueryRowContext": true,
			"Prepare":         true,
			"PrepareContext":  true,

			"QueryRowx":         true,
			"Queryx":            true,
			"MustExec":          true,
			"NamedExec":         true,
			"NamedQuery":        true,
			"NamedExecContext":  true,
			"NamedQueryContext": true,
			"Get":               true,
			"Select":            true,
			"GetContext":        true,
			"SelectContext":     true,

			"Raw":    true,
			"Where":  true,
			"Having": true,
			"Order":  true,
			"Group":  true,
			"Joins":  true,

			"NewRaw":     true,
			"ColumnExpr": true,
			"WhereOr":    true,

			"SendBatch": true,
		},
		ormQueryMethods: map[string]bool{

			"Raw":    true,
			"Exec":   true,
			"Where":  true,
			"Or":     true,
			"Not":    true,
			"Having": true,
			"Order":  true,
			"Group":  true,
			"Joins":  true,

			"NewRaw":     true,
			"WhereOr":    true,
			"ColumnExpr": true,
			"TableExpr":  true,
		},
		taintedVariables: make(map[string]bool),
		userInputPatterns: []string{
			"user", "input", "param", "query", "search", "filter",
			"id", "name", "email", "password", "username", "request",
			"body", "form", "data", "value", "arg", "args",
			"term", "keyword", "text", "content",
		},
		httpInputFuncs: map[string]map[string]bool{
			"http": {
				"Request": true,
			},
			"gin": {
				"Param":        true,
				"Query":        true,
				"PostForm":     true,
				"DefaultQuery": true,
				"GetQuery":     true,
				"BindJSON":     true,
				"ShouldBind":   true,
			},
			"echo": {
				"Param":      true,
				"QueryParam": true,
				"FormValue":  true,
				"Bind":       true,
			},
			"fiber": {
				"Params":     true,
				"Query":      true,
				"FormValue":  true,
				"BodyParser": true,
			},
			"chi": {
				"URLParam": true,
			},
			"mux": {
				"Vars": true,
			},
		},
	}
}

var sqlPattern = regexp.MustCompile(`(?i)(SELECT|INSERT|UPDATE|DELETE|DROP|CREATE|ALTER|TRUNCATE)\s+`)

var placeholderPattern = regexp.MustCompile(`(\?|\$\d+|:\w+|@\w+)`)

func (s *sQLInjectionScanner) scanFile(pass *analysis.Pass, file *ast.File) []sQLInjectionViolation {
	s.pass = pass
	var violations []sQLInjectionViolation

	ast.Inspect(file, func(n ast.Node) bool {
		switch node := n.(type) {
		case *ast.CallExpr:

			if v := s.checkCallExpr(node); v != nil {
				violations = append(violations, *v)
			}
		case *ast.BinaryExpr:

			if v := s.checkBinaryExpr(node); v != nil {
				violations = append(violations, *v)
			}
		}
		return true
	})

	return violations
}

func (s *sQLInjectionScanner) checkCallExpr(call *ast.CallExpr) *sQLInjectionViolation {

	methodName := s.getMethodName(call)
	if !s.queryFuncs[methodName] && !s.ormQueryMethods[methodName] {
		return nil
	}

	if s.isStmtMethod(call) {
		return nil
	}

	if s.isParameterizedQuery(call) {
		return nil
	}

	queryIdx := 0
	if strings.HasSuffix(methodName, "Context") {
		queryIdx = 1
	}

	if len(call.Args) <= queryIdx {
		return nil
	}

	arg := call.Args[queryIdx]

	if innerCall, ok := arg.(*ast.CallExpr); ok {
		if s.isDangerousFormatCall(innerCall) {
			if s.containsUserInput(innerCall) {
				return &sQLInjectionViolation{
					Pos:        call.Pos(),
					End:        call.End(),
					Message:    "SQL INJECTION: fmt.Sprintf with user input passed to " + methodName + "()",
					Severity:   sqliSeverityCritical,
					VulnType:   "sprintf",
					Suggestion: "Use parameterized queries with placeholders (?, $1, :name)",
					CodeFix:    s.generateParameterizedFix(methodName, arg),
				}
			}

			return &sQLInjectionViolation{
				Pos:        call.Pos(),
				End:        call.End(),
				Message:    "potential SQL injection: fmt.Sprintf result passed to " + methodName + "() - use parameterized queries",
				Severity:   sqliSeverityHigh,
				VulnType:   "sprintf",
				Suggestion: "Replace fmt.Sprintf with parameterized query using placeholders",
				CodeFix:    s.generateParameterizedFix(methodName, arg),
			}
		}

		if s.isHTTPInputCall(innerCall) {
			return &sQLInjectionViolation{
				Pos:        call.Pos(),
				End:        call.End(),
				Message:    "SQL INJECTION: HTTP input directly used in " + methodName + "()",
				Severity:   sqliSeverityCritical,
				VulnType:   "tainted",
				Suggestion: "Never use HTTP input directly in SQL - always use parameterized queries",
			}
		}
	}

	if binExpr, ok := arg.(*ast.BinaryExpr); ok {
		if binExpr.Op == token.ADD {
			if s.containsTaintedVariable(binExpr) {
				return &sQLInjectionViolation{
					Pos:        call.Pos(),
					End:        call.End(),
					Message:    "SQL INJECTION: string concatenation with user input in " + methodName + "()",
					Severity:   sqliSeverityCritical,
					VulnType:   "concat",
					Suggestion: "Use parameterized queries instead of string concatenation",
					CodeFix:    "Replace: db." + methodName + "(\"SELECT * FROM users WHERE id = \" + id)\nWith: db." + methodName + "(\"SELECT * FROM users WHERE id = ?\", id)",
				}
			}
			if s.containsStringVariable(binExpr) {
				return &sQLInjectionViolation{
					Pos:        call.Pos(),
					End:        call.End(),
					Message:    "potential SQL injection: string concatenation in " + methodName + "()",
					Severity:   sqliSeverityHigh,
					VulnType:   "concat",
					Suggestion: "Use parameterized queries instead of string concatenation",
				}
			}
		}
	}

	if ident := getIdent(arg); ident != nil {
		if s.isTaintedVariable(ident.Name) && !s.isConstant(arg) {
			return &sQLInjectionViolation{
				Pos:        call.Pos(),
				End:        call.End(),
				Message:    fmt.Sprintf("SQL INJECTION: potentially tainted variable '%s' used in %s ()", ident.Name, methodName),
				Severity:   sqliSeverityHigh,
				VulnType:   "tainted",
				Suggestion: fmt.Sprintf("Validate and sanitize '%s' or use parameterized queries", ident.Name),
			}
		}
		if s.mightBeDynamicQuery(ident) && !s.isConstant(arg) {
			return &sQLInjectionViolation{
				Pos:        call.Pos(),
				End:        call.End(),
				Message:    "review SQL query in " + methodName + "(): ensure '" + ident.Name + "' is not built with user input",
				Severity:   sqliSeverityMedium,
				VulnType:   "variable",
				Suggestion: "Audit the construction of '" + ident.Name + "' to ensure it doesn't contain user input",
			}
		}
	}

	if s.ormQueryMethods[methodName] {
		if v := s.checkORMRawMethod(call, methodName); v != nil {
			return v
		}
	}

	return nil
}

func (s *sQLInjectionScanner) checkORMRawMethod(call *ast.CallExpr, methodName string) *sQLInjectionViolation {

	if len(call.Args) == 0 {
		return nil
	}

	firstArg := call.Args[0]

	if _, ok := firstArg.(*ast.BasicLit); !ok {

		if ident := getIdent(firstArg); ident != nil {
			if s.isTaintedVariable(ident.Name) && !s.isConstant(firstArg) {
				return &sQLInjectionViolation{
					Pos:        call.Pos(),
					End:        call.End(),
					Message:    "SQL INJECTION risk: " + methodName + "() with potentially tainted variable",
					Severity:   sqliSeverityHigh,
					VulnType:   "orm_raw",
					Suggestion: "Use parameterized syntax: db." + methodName + "(\"field = ?\", value)",
				}
			}
		}
	}

	return nil
}

func (s *sQLInjectionScanner) generateParameterizedFix(methodName string, arg ast.Expr) string {
	return "Replace fmt.Sprintf with parameterized query:\n" +
		"  Before: db." + methodName + "(fmt.Sprintf(\"SELECT * FROM users WHERE id = %d\", id))\n" +
		"  After:  db." + methodName + "(\"SELECT * FROM users WHERE id = ?\", id)"
}

func (s *sQLInjectionScanner) isHTTPInputCall(call *ast.CallExpr) bool {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return false
	}

	methodName := sel.Sel.Name

	httpMethods := map[string]bool{
		"Param": true, "Query": true, "PostForm": true,
		"FormValue": true, "QueryParam": true, "Params": true,
		"GetQuery": true, "DefaultQuery": true, "BodyParser": true,
		"Bind": true, "BindJSON": true, "ShouldBind": true,
		"URLParam": true, "Vars": true,
	}

	return httpMethods[methodName]
}

func (s *sQLInjectionScanner) isConstant(expr ast.Expr) bool {
	if expr == nil {
		return false
	}
	if s.pass != nil && s.pass.TypesInfo != nil {
		if ident := getIdent(expr); ident != nil {
			if obj := s.pass.TypesInfo.ObjectOf(ident); obj != nil {
				_, ok := obj.(*types.Const)
				return ok
			}
		}
	}
	if ident, ok := expr.(*ast.Ident); ok {
		if ident.Obj != nil && ident.Obj.Kind == ast.Con {
			return true
		}
	}
	return false
}

func getIdent(expr ast.Expr) *ast.Ident {
	switch e := expr.(type) {
	case *ast.Ident:
		return e
	case *ast.SelectorExpr:
		return e.Sel
	default:
		return nil
	}
}

func (s *sQLInjectionScanner) getConstantValue(expr ast.Expr) (string, bool) {
	if expr == nil {
		return "", false
	}
	if s.pass != nil && s.pass.TypesInfo != nil {
		if ident := getIdent(expr); ident != nil {
			if obj := s.pass.TypesInfo.ObjectOf(ident); obj != nil {
				if c, ok := obj.(*types.Const); ok {
					val := c.Val().ExactString()

					if strings.HasPrefix(val, "\"") && strings.HasSuffix(val, "\"") {
						return val[1 : len(val)-1], true
					}
					return val, true
				}
			}
		}
	}
	if ident, ok := expr.(*ast.Ident); ok {
		if ident.Obj != nil && ident.Obj.Kind == ast.Con {
			if vs, ok := ident.Obj.Decl.(*ast.ValueSpec); ok {
				for i, name := range vs.Names {
					if name.Name == ident.Name && i < len(vs.Values) {
						if lit, ok := vs.Values[i].(*ast.BasicLit); ok && lit.Kind == token.STRING {
							val := lit.Value
							if strings.HasPrefix(val, "\"") && strings.HasSuffix(val, "\"") {
								return val[1 : len(val)-1], true
							}
							return val, true
						}
					}
				}
			}
		}
	}
	return "", false
}

func (s *sQLInjectionScanner) isTaintedVariable(name string) bool {
	lowerName := strings.ToLower(name)
	for _, pattern := range s.userInputPatterns {
		if strings.Contains(lowerName, pattern) {
			return true
		}
	}
	return s.taintedVariables[name]
}

func (s *sQLInjectionScanner) containsTaintedVariable(expr ast.Expr) bool {
	hasTainted := false

	ast.Inspect(expr, func(n ast.Node) bool {
		if ident, ok := n.(*ast.Ident); ok {
			if s.isTaintedVariable(ident.Name) && !s.isConstant(ident) {
				hasTainted = true
				return false
			}
		}
		return true
	})

	return hasTainted
}

func (s *sQLInjectionScanner) markVariableAsTainted(name string) {
	s.taintedVariables[name] = true
}

func (s *sQLInjectionScanner) isStmtMethod(call *ast.CallExpr) bool {
	if sel, ok := call.Fun.(*ast.SelectorExpr); ok {
		if s.pass != nil && s.pass.TypesInfo != nil {
			if selObj := s.pass.TypesInfo.Uses[sel.Sel]; selObj != nil {
				if sig, ok := selObj.Type().(*types.Signature); ok {
					if recv := sig.Recv(); recv != nil {
						recvType := recv.Type().String()
						if strings.Contains(recvType, "sql.Stmt") || strings.Contains(recvType, "sqlx.Stmt") || strings.Contains(recvType, "NamedStmt") {
							return true
						}
					}
				}
			}
		} else {

			if ident, ok := sel.X.(*ast.Ident); ok {
				name := strings.ToLower(ident.Name)
				if strings.Contains(name, "stmt") {
					return true
				}
			}
		}
	}
	return false
}

func (s *sQLInjectionScanner) isParameterizedQuery(call *ast.CallExpr) bool {
	methodName := s.getMethodName(call)
	queryIdx := 0

	if strings.HasSuffix(methodName, "Context") {
		queryIdx = 1
	}

	if len(call.Args) <= queryIdx+1 {
		return false
	}

	queryArg := call.Args[queryIdx]
	var queryStr string
	if lit, ok := queryArg.(*ast.BasicLit); ok && lit.Kind == token.STRING {
		queryStr = lit.Value
	} else if val, ok := s.getConstantValue(queryArg); ok {
		queryStr = val
	}

	if queryStr == "" {
		return false
	}

	return placeholderPattern.MatchString(queryStr)
}

func (s *sQLInjectionScanner) checkBinaryExpr(expr *ast.BinaryExpr) *sQLInjectionViolation {
	if expr.Op != token.ADD {
		return nil
	}

	if s.isSQLStringConcat(expr) && s.containsStringVariable(expr) {
		return &sQLInjectionViolation{
			Pos:      expr.Pos(),
			End:      expr.End(),
			Message:  "potential SQL injection: string concatenation with SQL keywords - use parameterized queries",
			Severity: sqliSeverityMedium,
			VulnType: "concat",
		}
	}

	return nil
}

func (s *sQLInjectionScanner) getMethodName(call *ast.CallExpr) string {
	switch fun := call.Fun.(type) {
	case *ast.SelectorExpr:
		return fun.Sel.Name
	case *ast.Ident:
		return fun.Name
	}
	return ""
}

func (s *sQLInjectionScanner) isDangerousFormatCall(call *ast.CallExpr) bool {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return false
	}

	pkgIdent, ok := sel.X.(*ast.Ident)
	if !ok {
		return false
	}

	if funcs, ok := s.dangerousFuncs[pkgIdent.Name]; ok {
		return funcs[sel.Sel.Name]
	}

	return false
}

func (s *sQLInjectionScanner) containsUserInput(call *ast.CallExpr) bool {
	if len(call.Args) < 2 {
		return false
	}

	for i, arg := range call.Args {
		if i == 0 {

			continue
		}

		if _, ok := arg.(*ast.BasicLit); !ok {

			if s.isConstant(arg) {
				continue
			}
			return true
		}
	}

	return false
}

func (s *sQLInjectionScanner) containsStringVariable(expr ast.Expr) bool {
	hasVariable := false

	ast.Inspect(expr, func(n ast.Node) bool {
		switch node := n.(type) {
		case *ast.Ident:

			if s.isConstant(node) {
				return true
			}
			if node.Obj != nil {
				hasVariable = true
				return false
			}
		case *ast.CallExpr:

			hasVariable = true
			return false
		}
		return true
	})

	return hasVariable
}

func (s *sQLInjectionScanner) isSQLStringConcat(expr *ast.BinaryExpr) bool {

	if s.isQueryString(expr.X) {
		return true
	}

	if s.isQueryString(expr.Y) {
		return true
	}
	return false
}

func (s *sQLInjectionScanner) isQueryString(expr ast.Expr) bool {
	var val string
	if lit, ok := expr.(*ast.BasicLit); ok && lit.Kind == token.STRING {
		val = lit.Value
	} else if v, ok := s.getConstantValue(expr); ok {
		val = v
	}

	if val == "" {
		return false
	}

	value := strings.ToUpper(val)
	return sqlPattern.MatchString(value)
}

func (s *sQLInjectionScanner) mightBeDynamicQuery(ident *ast.Ident) bool {
	name := strings.ToLower(ident.Name)
	return strings.Contains(name, "query") ||
		strings.Contains(name, "sql") ||
		strings.Contains(name, "stmt")
}

func analyzeSQLInjection(pass *analysis.Pass, file *ast.File) {
	scanner := newSQLInjectionScanner()
	violations := scanner.scanFile(pass, file)

	for _, v := range violations {
		message := v.Message
		if v.Suggestion != "" {
			message += "\n  Suggestion: " + v.Suggestion
		}
		if v.CodeFix != "" {
			message += "\n  Fix: " + v.CodeFix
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

func getSQLInjectionViolations(pass *analysis.Pass, file *ast.File) []sQLInjectionViolation {
	scanner := newSQLInjectionScanner()
	return scanner.scanFile(pass, file)
}

func scanFileAST(fset *token.FileSet, file *ast.File) []sQLInjectionViolation {
	scanner := newSQLInjectionScanner()
	return scanner.scanFileNoPass(fset, file)
}

func (s *sQLInjectionScanner) scanFileNoPass(fset *token.FileSet, file *ast.File) []sQLInjectionViolation {
	s.pass = nil
	var violations []sQLInjectionViolation

	ast.Inspect(file, func(n ast.Node) bool {
		switch node := n.(type) {
		case *ast.CallExpr:
			if v := s.checkCallExpr(node); v != nil {
				violations = append(violations, *v)
			}
		case *ast.BinaryExpr:
			if v := s.checkBinaryExpr(node); v != nil {
				violations = append(violations, *v)
			}
		}
		return true
	})

	return violations
}
