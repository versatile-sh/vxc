package loggercheck

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/printer"
	"go/token"
	"go/types"
	"slices"
	"strings"
	"unicode/utf8"

	"golang.org/x/tools/go/analysis"
)

const diagnosticCategory = "logging"

type callContext struct {
	expr      *ast.CallExpr
	signature *types.Signature
	nilness   *nilnessIndex
}

type checkConfig struct {
	filter           string
	requireStringKey bool
	noPrintfLike     bool
	nilStringer      bool
}

var stringerType = func() *types.Interface {
	stringMethod := types.NewFunc(token.NoPos, nil, "String", types.NewSignatureType(
		nil,
		nil,
		nil,
		types.NewTuple(),
		types.NewTuple(types.NewVar(token.NoPos, nil, "", types.Typ[types.String])),
		false,
	))
	iface := types.NewInterfaceType([]*types.Func{stringMethod}, nil)
	iface.Complete()
	return iface
}()

func executeChecker(pass *analysis.Pass, call callContext, cfg checkConfig) {
	params := call.signature.Params()
	startIndex := params.Len() - 1

	if len(call.expr.Args) < startIndex {
		return
	}

	iface, ok := types.Unalias(params.At(startIndex).Type().(*types.Slice).Elem()).(*types.Interface)
	if !ok || !iface.Empty() {
		return
	}

	keyValuesArgs := filterKeyAndValues(pass, call.expr.Args[startIndex:], cfg.filter)

	if len(keyValuesArgs)%2 != 0 {
		firstArg := keyValuesArgs[0]
		lastArg := keyValuesArgs[len(keyValuesArgs)-1]
		pass.Report(analysis.Diagnostic{
			Pos:      firstArg.Pos(),
			End:      lastArg.End(),
			Category: diagnosticCategory,
			Message:  "odd number of arguments passed as key-value pairs for logging",
		})
	}

	if cfg.requireStringKey {
		checkLoggingKey(pass, keyValuesArgs)
	}

	if cfg.nilStringer {
		checkStringerValues(pass, call, keyValuesArgs)
	}

	if cfg.noPrintfLike {
		checkPrintfLikeSpecifier(pass, call.expr.Args)
	}
}

func checkStringerValues(pass *analysis.Pass, call callContext, keyAndValues []ast.Expr) {
	for i := 1; i < len(keyAndValues); i += 2 {
		arg := keyAndValues[i]
		typ := types.Unalias(pass.TypesInfo.TypeOf(arg))
		ptr, ok := typ.(*types.Pointer)
		if !ok {
			continue
		}

		elem := types.Unalias(ptr.Elem())
		if !types.Implements(elem, stringerType) || !types.Implements(ptr, stringerType) {
			continue
		}

		if call.nilness.nonNilVariadicArg(call.expr, slices.Index(call.expr.Args, arg)) {
			continue
		}

		pass.Report(analysis.Diagnostic{
			Pos:      arg.Pos(),
			End:      arg.End(),
			Category: diagnosticCategory,
			Message:  "logging value may panic when nil because its element type implements fmt.Stringer",
		})
	}
}

func filterKeyAndValues(pass *analysis.Pass, keyAndValues []ast.Expr, objName string) []ast.Expr {
	if objName == "" {
		return keyAndValues
	}
	filtered := make([]ast.Expr, 0, len(keyAndValues))
	for _, arg := range keyAndValues {
		switch arg := arg.(type) {
		case *ast.CallExpr, *ast.Ident:
			typ := types.Unalias(pass.TypesInfo.TypeOf(arg))
			if named, ok := typ.(*types.Named); ok {
				if obj := named.Obj(); obj != nil && obj.Name() == objName {
					continue
				}
			}
		}
		filtered = append(filtered, arg)
	}
	return filtered
}

func checkLoggingKey(pass *analysis.Pass, keyAndValues []ast.Expr) {
	for i := 0; i < len(keyAndValues); i += 2 {
		arg := keyAndValues[i]
		if value, ok := extractValueFromStringArg(pass, arg); ok {
			if isASCII(value) {
				continue
			}

			pass.Report(analysis.Diagnostic{
				Pos:      arg.Pos(),
				End:      arg.End(),
				Category: diagnosticCategory,
				Message: fmt.Sprintf(
					"logging keys are expected to be alphanumeric strings, please remove any non-latin characters from %q",
					value),
			})
		} else {
			pass.Report(analysis.Diagnostic{
				Pos:      arg.Pos(),
				End:      arg.End(),
				Category: diagnosticCategory,
				Message: fmt.Sprintf(
					"logging keys are expected to be inlined constant strings, please replace %q provided with string",
					renderNodeEllipsis(pass.Fset, arg)),
			})
		}
	}
}

func checkPrintfLikeSpecifier(pass *analysis.Pass, args []ast.Expr) {
	for _, arg := range args {
		format, ok := extractValueFromStringArg(pass, arg)
		if !ok {
			continue
		}

		if specifier, ok := isPrintfLike(format); ok {
			pass.Report(analysis.Diagnostic{
				Pos:      arg.Pos(),
				End:      arg.End(),
				Category: diagnosticCategory,
				Message:  fmt.Sprintf("logging message should not use format specifier %q", specifier),
			})

			return
		}
	}
}

func extractValueFromStringArg(pass *analysis.Pass, arg ast.Expr) (string, bool) {
	if typeAndValue, ok := pass.TypesInfo.Types[arg]; ok {
		if typ, ok := typeAndValue.Type.(*types.Basic); ok && typ.Kind() == types.String && typeAndValue.Value != nil {
			return constant.StringVal(typeAndValue.Value), true
		}
	}
	return "", false
}

func renderNodeEllipsis(fset *token.FileSet, v any) string {
	const maxLen = 20

	buf := &strings.Builder{}
	_ = printer.Fprint(buf, fset, v)
	s := buf.String()
	if utf8.RuneCountInString(s) > maxLen {
		i := 0
		for n := 0; n < maxLen-3; n++ {
			_, size := utf8.DecodeRuneInString(s[i:])
			i += size
		}
		s = s[:i] + "..."
	}
	return s
}

func isASCII(s string) bool {
	for _, r := range s {
		if r >= utf8.RuneSelf {
			return false
		}
	}
	return true
}
