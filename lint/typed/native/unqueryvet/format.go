package unqueryvet

import (
	"go/ast"
	"go/token"
	"strings"

	"golang.org/x/tools/go/analysis"
)

var formatFunctions = map[string]int{

	"fmt.Sprintf": 0,
	"fmt.Printf":  0,
	"fmt.Fprintf": 1,
	"fmt.Errorf":  0,
	"fmt.Fscanf":  1,
	"fmt.Sscanf":  1,
	"Sprintf":     0,
	"Printf":      0,
	"Errorf":      0,

	"log.Printf":    0,
	"log.Fatalf":    0,
	"log.Panicf":    0,
	"log.Logf":      1,
	"Logger.Printf": 0,
	"Logger.Fatalf": 0,
	"Logger.Panicf": 0,

	"testing.T.Logf":   0,
	"testing.T.Errorf": 0,
	"testing.T.Fatalf": 0,
	"testing.T.Skipf":  0,
	"testing.B.Logf":   0,
	"testing.B.Errorf": 0,
	"testing.B.Fatalf": 0,
	"T.Logf":           0,
	"T.Errorf":         0,
	"T.Fatalf":         0,
	"B.Logf":           0,
	"B.Errorf":         0,
	"B.Fatalf":         0,

	"errors.Errorf": 0,
	"errors.Wrapf":  1,

	"errors.WithMessagef": 1,

	"logrus.Infof":  0,
	"logrus.Warnf":  0,
	"logrus.Errorf": 0,
	"logrus.Debugf": 0,
	"logrus.Fatalf": 0,
	"logrus.Panicf": 0,
	"logrus.Tracef": 0,
	"logrus.Printf": 0,
	"Entry.Infof":   0,
	"Entry.Warnf":   0,
	"Entry.Errorf":  0,
	"Entry.Debugf":  0,

	"zap.S.Infof":          0,
	"zap.S.Warnf":          0,
	"zap.S.Errorf":         0,
	"zap.S.Debugf":         0,
	"zap.S.Fatalf":         0,
	"zap.S.Panicf":         0,
	"SugaredLogger.Infof":  0,
	"SugaredLogger.Warnf":  0,
	"SugaredLogger.Errorf": 0,
	"SugaredLogger.Debugf": 0,
}

type formatStringAnalyzer struct {
	pass *analysis.Pass
	cfg  *unqueryvetSettings
}

func newFormatStringAnalyzer(pass *analysis.Pass, cfg *unqueryvetSettings) *formatStringAnalyzer {
	return &formatStringAnalyzer{
		pass: pass,
		cfg:  cfg,
	}
}

func (fsa *formatStringAnalyzer) analyzeFormatCall(call *ast.CallExpr) bool {

	funcName := fsa.getFunctionName(call)
	if funcName == "" {
		return false
	}

	argIndex, ok := formatFunctions[funcName]
	if !ok {
		return false
	}

	formatStr, ok := fsa.extractFormatString(call, argIndex)
	if !ok {
		return false
	}

	normalized := normalizeSQLQuery("\"" + formatStr + "\"")
	return isSelectStarQuery(normalized, fsa.cfg)
}

func (fsa *formatStringAnalyzer) getFunctionName(call *ast.CallExpr) string {
	switch fun := call.Fun.(type) {
	case *ast.SelectorExpr:

		switch x := fun.X.(type) {
		case *ast.Ident:

			return x.Name + "." + fun.Sel.Name
		case *ast.SelectorExpr:

			if ident, ok := x.X.(*ast.Ident); ok {
				return ident.Name + "." + x.Sel.Name + "." + fun.Sel.Name
			}

			return x.Sel.Name + "." + fun.Sel.Name
		case *ast.CallExpr:

			return fun.Sel.Name
		}
		return fun.Sel.Name
	case *ast.Ident:

		return fun.Name
	}
	return ""
}

func (fsa *formatStringAnalyzer) extractFormatString(call *ast.CallExpr, argIndex int) (string, bool) {
	if argIndex < 0 || argIndex >= len(call.Args) {
		return "", false
	}

	arg := call.Args[argIndex]

	if lit, ok := arg.(*ast.BasicLit); ok && lit.Kind == token.STRING {
		return strings.Trim(lit.Value, "`\""), true
	}

	if ident, ok := arg.(*ast.Ident); ok {
		if ident.Obj != nil && ident.Obj.Kind == ast.Con {

			if valueSpec, ok := ident.Obj.Decl.(*ast.ValueSpec); ok {
				for _, value := range valueSpec.Values {
					if lit, ok := value.(*ast.BasicLit); ok && lit.Kind == token.STRING {
						return strings.Trim(lit.Value, "`\""), true
					}
				}
			}
		}
	}

	return "", false
}

func checkFormatFunction(pass *analysis.Pass, call *ast.CallExpr, cfg *unqueryvetSettings) bool {
	analyzer := newFormatStringAnalyzer(pass, cfg)
	return analyzer.analyzeFormatCall(call)
}

func isFormatFunction(call *ast.CallExpr) bool {
	var funcName string

	switch fun := call.Fun.(type) {
	case *ast.SelectorExpr:
		switch x := fun.X.(type) {
		case *ast.Ident:
			funcName = x.Name + "." + fun.Sel.Name
		case *ast.SelectorExpr:
			if ident, ok := x.X.(*ast.Ident); ok {
				funcName = ident.Name + "." + x.Sel.Name + "." + fun.Sel.Name
			} else {
				funcName = x.Sel.Name + "." + fun.Sel.Name
			}
		default:
			funcName = fun.Sel.Name
		}
	case *ast.Ident:
		funcName = fun.Name
	}

	_, ok := formatFunctions[funcName]
	return ok
}
