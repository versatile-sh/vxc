// Package st1013 is staticcheck's ST1013: a numeric HTTP status code where net/http has a constant for it.
package st1013

import (
	"fmt"
	"go/ast"
	"go/constant"
	"slices"
	"strconv"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/versatile-sh/vxc/lint/typed/native/config"
	"github.com/versatile-sh/vxc/lint/typed/native/internal/check"
)

// Analyzer reports an integer literal given as the status code of net/http's Error, Redirect, StatusText or
// RedirectHandler, outside generated files and the http_status_code_whitelist setting, with a fix naming the constant.
var Analyzer = &analysis.Analyzer{
	Name:     "ST1013",
	Doc:      "Should use constants for HTTP error codes, not magic numbers",
	URL:      "https://staticcheck.dev/docs/checks/#ST1013",
	Requires: []*analysis.Analyzer{inspect.Analyzer, config.Analyzer},
	Run:      run,
}

var callees = check.NewSymbols("net/http.Error", "net/http.Redirect", "net/http.StatusText", "net/http.RedirectHandler")

func position(name string) int {
	switch name {
	case "net/http.Error":
		return 2
	case "net/http.Redirect":
		return 3
	case "net/http.StatusText":
		return 0
	}
	return 1
}

func run(pass *analysis.Pass) (any, error) {
	if check.Rejects(!check.Imports(pass.Pkg, "net/http")) || !check.Visible(pass, "net/http") {
		return nil, nil
	}
	info := pass.TypesInfo
	r := check.NewReporter(pass)
	pass.ResultOf[inspect.Analyzer].(*inspector.Inspector).Preorder([]ast.Node{(*ast.CallExpr)(nil)}, func(n ast.Node) {
		call := n.(*ast.CallExpr)
		name := callees.Of(info, call.Fun)
		if name == "" || typeutil.Callee(info, call) != check.Func(info, call.Fun) {
			return
		}
		arg := position(name)
		if arg >= len(call.Args) {
			return
		}
		value, ok := check.IntegerLiteral(info, call.Args[arg])
		if !ok {
			return
		}
		code, ok := constant.Int64Val(value)
		if !ok || slices.Contains(config.For(pass).HTTPStatusCodeWhitelist, strconv.FormatInt(code, 10)) {
			return
		}
		s := statusName(code)
		if s == "" {
			return
		}
		lit := call.Args[arg]
		r.ReportHandwritten(lit, fmt.Sprintf("should use constant http.%s instead of numeric literal %d", s, code), analysis.SuggestedFix{
			Message:   fmt.Sprintf("Use http.%s instead of %d", s, code),
			TextEdits: []analysis.TextEdit{{Pos: lit.Pos(), End: lit.End(), NewText: []byte("http." + s)}},
		})
	})
	return nil, nil
}

func statusName(code int64) string {
	switch code {
	case 100:
		return "StatusContinue"
	case 101:
		return "StatusSwitchingProtocols"
	case 102:
		return "StatusProcessing"
	case 200:
		return "StatusOK"
	case 201:
		return "StatusCreated"
	case 202:
		return "StatusAccepted"
	case 203:
		return "StatusNonAuthoritativeInfo"
	case 204:
		return "StatusNoContent"
	case 205:
		return "StatusResetContent"
	case 206:
		return "StatusPartialContent"
	case 207:
		return "StatusMultiStatus"
	case 208:
		return "StatusAlreadyReported"
	case 226:
		return "StatusIMUsed"
	case 300:
		return "StatusMultipleChoices"
	case 301:
		return "StatusMovedPermanently"
	case 302:
		return "StatusFound"
	case 303:
		return "StatusSeeOther"
	case 304:
		return "StatusNotModified"
	case 305:
		return "StatusUseProxy"
	case 307:
		return "StatusTemporaryRedirect"
	case 308:
		return "StatusPermanentRedirect"
	case 400:
		return "StatusBadRequest"
	case 401:
		return "StatusUnauthorized"
	case 402:
		return "StatusPaymentRequired"
	case 403:
		return "StatusForbidden"
	case 404:
		return "StatusNotFound"
	case 405:
		return "StatusMethodNotAllowed"
	case 406:
		return "StatusNotAcceptable"
	case 407:
		return "StatusProxyAuthRequired"
	case 408:
		return "StatusRequestTimeout"
	case 409:
		return "StatusConflict"
	case 410:
		return "StatusGone"
	case 411:
		return "StatusLengthRequired"
	case 412:
		return "StatusPreconditionFailed"
	case 413:
		return "StatusRequestEntityTooLarge"
	case 414:
		return "StatusRequestURITooLong"
	case 415:
		return "StatusUnsupportedMediaType"
	case 416:
		return "StatusRequestedRangeNotSatisfiable"
	case 417:
		return "StatusExpectationFailed"
	case 418:
		return "StatusTeapot"
	case 422:
		return "StatusUnprocessableEntity"
	case 423:
		return "StatusLocked"
	case 424:
		return "StatusFailedDependency"
	case 426:
		return "StatusUpgradeRequired"
	case 428:
		return "StatusPreconditionRequired"
	case 429:
		return "StatusTooManyRequests"
	case 431:
		return "StatusRequestHeaderFieldsTooLarge"
	case 451:
		return "StatusUnavailableForLegalReasons"
	case 500:
		return "StatusInternalServerError"
	case 501:
		return "StatusNotImplemented"
	case 502:
		return "StatusBadGateway"
	case 503:
		return "StatusServiceUnavailable"
	case 504:
		return "StatusGatewayTimeout"
	case 505:
		return "StatusHTTPVersionNotSupported"
	case 506:
		return "StatusVariantAlsoNegotiates"
	case 507:
		return "StatusInsufficientStorage"
	case 508:
		return "StatusLoopDetected"
	case 510:
		return "StatusNotExtended"
	case 511:
		return "StatusNetworkAuthenticationRequired"
	}
	return ""
}
