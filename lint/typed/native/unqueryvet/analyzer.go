package unqueryvet

import (
	"go/ast"
	"go/token"
	"regexp"
	"strconv"
	"strings"
	"sync"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
)

const (
	defaultWarningMessage = "avoid SELECT * - explicitly specify needed columns for better performance, maintainability and stability"
)

var whitespaceRun = sync.OnceValue(func() *regexp.Regexp { return regexp.MustCompile(`\s+`) })

var (
	aliasedWildcardPattern = sync.OnceValue(func() *regexp.Regexp {
		return regexp.MustCompile(`(?i)SELECT\s+(?:[A-Za-z_][A-Za-z0-9_]*\s*\.\s*\*\s*,?\s*)+`)
	})

	subquerySelectStarPattern = sync.OnceValue(func() *regexp.Regexp { return regexp.MustCompile(`(?i)\(\s*SELECT\s+\*`) })
)

type analysisContext struct {
	pass   *analysis.Pass
	cfg    *unqueryvetSettings
	filter *filterContext
}

func runWithConfig(pass *analysis.Pass, cfg *unqueryvetSettings) (any, error) {
	insp := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)

	if cfg == nil {
		defaultSettings := defaultSettings()
		cfg = &defaultSettings
	}

	filter, err := newFilterContext(cfg)
	if err != nil {

		filter = nil
	}

	if filter != nil && len(pass.Files) > 0 {
		fileName := pass.Fset.File(pass.Files[0].Pos()).Name()
		if filter.isIgnoredFile(fileName) {
			return nil, nil
		}
	}

	ctx := &analysisContext{
		pass:   pass,
		cfg:    cfg,
		filter: filter,
	}

	nodeFilter := []ast.Node{
		(*ast.CallExpr)(nil),
		(*ast.File)(nil),
		(*ast.AssignStmt)(nil),
		(*ast.GenDecl)(nil),
		(*ast.BinaryExpr)(nil),
	}

	insp.Preorder(nodeFilter, ctx.handleNode)

	return nil, nil
}

func (ctx *analysisContext) handleNode(n ast.Node) {
	switch node := n.(type) {
	case *ast.File:
		ctx.handleFileNode(node)
	case *ast.AssignStmt:

		checkAssignStmt(ctx.pass, node, ctx.cfg)
	case *ast.GenDecl:

		checkGenDecl(ctx.pass, node, ctx.cfg)
	case *ast.CallExpr:
		ctx.handleCallExpr(node)

	case *ast.BinaryExpr:
		ctx.handleBinaryExpr(node)
	}
}

func (ctx *analysisContext) handleFileNode(node *ast.File) {

	if ctx.cfg.n1DetectionEnabled {
		analyzeN1(ctx.pass, node)
	}
	if ctx.cfg.sqlInjectionDetectionEnabled {
		analyzeSQLInjection(ctx.pass, node)
	}
	if ctx.cfg.txLeakDetectionEnabled {
		analyzeTxLeaks(ctx.pass, node)
	}
}

func (ctx *analysisContext) handleCallExpr(node *ast.CallExpr) {
	if ctx.filter != nil && ctx.filter.isIgnoredFunction(node) {
		return
	}

	if ctx.cfg.checkFormatStrings && checkFormatFunction(ctx.pass, node, ctx.cfg) {
		ctx.pass.Report(analysis.Diagnostic{
			Pos:     node.Pos(),
			Message: getDetailedWarningMessage("format_string"),
		})
		return
	}

	if ctx.cfg.builders != nil && ctx.cfg.builders.HasCheckers() {
		violations := ctx.cfg.builders.Check(ctx.pass.TypesInfo, node)
		for _, v := range violations {
			ctx.pass.Report(analysis.Diagnostic{
				Pos:     v.Pos,
				End:     v.End,
				Message: v.Message,
			})
		}
		if len(violations) > 0 {
			return
		}
	}

	checkCallExpr(ctx.pass, node, ctx.cfg)
}

func (ctx *analysisContext) handleBinaryExpr(node *ast.BinaryExpr) {
	if ctx.cfg.checkStringConcat && checkConcatenation(ctx.pass, node, ctx.cfg) {
		ctx.pass.Report(analysis.Diagnostic{
			Pos:     node.Pos(),
			Message: getDetailedWarningMessage("concat"),
		})
	}
}

func checkAssignStmt(pass *analysis.Pass, stmt *ast.AssignStmt, cfg *unqueryvetSettings) {

	for _, expr := range stmt.Rhs {

		if lit, ok := expr.(*ast.BasicLit); ok && lit.Kind == token.STRING {
			content := normalizeSQLQuery(lit.Value)
			if isSelectStarQuery(content, cfg) {
				pass.Report(analysis.Diagnostic{
					Pos:     lit.Pos(),
					Message: getWarningMessage(),
				})
			}
		}
	}
}

func checkGenDecl(pass *analysis.Pass, decl *ast.GenDecl, cfg *unqueryvetSettings) {

	if decl.Tok != token.CONST && decl.Tok != token.VAR {
		return
	}

	for _, spec := range decl.Specs {

		valueSpec, ok := spec.(*ast.ValueSpec)
		if !ok {
			continue
		}

		for _, value := range valueSpec.Values {

			if lit, ok := value.(*ast.BasicLit); ok && lit.Kind == token.STRING {
				content := normalizeSQLQuery(lit.Value)
				if isSelectStarQuery(content, cfg) {
					pass.Report(analysis.Diagnostic{
						Pos:     lit.Pos(),
						Message: getWarningMessage(),
					})
				}
			}
		}
	}
}

func checkCallExpr(pass *analysis.Pass, call *ast.CallExpr, cfg *unqueryvetSettings) {

	for _, arg := range call.Args {
		if lit, ok := arg.(*ast.BasicLit); ok && lit.Kind == token.STRING {
			content := normalizeSQLQuery(lit.Value)
			if isSelectStarQuery(content, cfg) {
				pass.Report(analysis.Diagnostic{
					Pos:     lit.Pos(),
					Message: getWarningMessage(),
				})
			}
		}
	}
}

func normalizeSQLQuery(query string) string {
	if len(query) < 2 {
		return query
	}

	first, last := query[0], query[len(query)-1]

	if first == '"' && last == '"' {

		if !strings.Contains(query, "\\") {
			query = trimQuotes(query)
		} else if unquoted, err := strconv.Unquote(query); err == nil {

			query = unquoted
		} else {

			query = trimQuotes(query)
		}
	} else if first == '`' && last == '`' {

		query = trimQuotes(query)
	}

	lines := strings.Split(query, "\n")
	var processedParts []string

	for _, line := range lines {

		if idx := strings.Index(line, "--"); idx != -1 {
			line = line[:idx]
		}

		if trimmed := strings.TrimSpace(line); trimmed != "" {
			processedParts = append(processedParts, trimmed)
		}
	}

	query = strings.Join(processedParts, " ")
	query = strings.ToUpper(query)
	query = strings.ReplaceAll(query, "\t", " ")
	query = whitespaceRun().ReplaceAllString(query, " ")

	return strings.TrimSpace(query)
}

func trimQuotes(query string) string {
	return query[1 : len(query)-1]
}

func isSelectStarQuery(query string, cfg *unqueryvetSettings) bool {

	for _, re := range cfg.compiledAllowed {
		if re.MatchString(query) {
			return false
		}
	}

	upperQuery := strings.ToUpper(query)

	if strings.Contains(upperQuery, "SELECT *") {

		sqlKeywords := []string{"FROM", "WHERE", "JOIN", "GROUP", "ORDER", "HAVING", "UNION", "LIMIT"}
		for _, keyword := range sqlKeywords {
			if strings.Contains(upperQuery, keyword) {
				return true
			}
		}

		trimmed := strings.TrimSpace(upperQuery)
		if trimmed == "SELECT *" {
			return true
		}
	}

	if cfg.checkAliasedWildcard && isSelectAliasStarQuery(query) {
		return true
	}

	if cfg.checkSubqueries && isSelectStarInSubquery(query) {
		return true
	}

	return false
}

func isSelectAliasStarQuery(query string) bool {
	return aliasedWildcardPattern().MatchString(query)
}

func isSelectStarInSubquery(query string) bool {
	return subquerySelectStarPattern().MatchString(query)
}

func getWarningMessage() string {
	return defaultWarningMessage
}

func getDetailedWarningMessage(context string) string {
	switch context {
	case "sql_builder":
		return "avoid SELECT * in SQL builder - explicitly specify columns to prevent unnecessary data transfer and schema change issues"
	case "nested":
		return "avoid SELECT * in subquery - can cause performance issues and unexpected results when schema changes"
	case "empty_select":
		return "SQL builder Select() without columns defaults to SELECT * - add specific columns with .Columns() method"
	case "aliased_wildcard":
		return "avoid SELECT alias.* - explicitly specify columns like alias.id, alias.name for better maintainability"
	case "subquery":
		return "avoid SELECT * in subquery - specify columns explicitly to prevent issues when schema changes"
	case "concat":
		return "avoid SELECT * in concatenated query - explicitly specify needed columns"
	case "format_string":
		return "avoid SELECT * in format string - explicitly specify needed columns"
	default:
		return defaultWarningMessage
	}
}
