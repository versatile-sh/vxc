package errorlint

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"strings"

	"codeberg.org/polyfloyd/go-errorlint/errorlint"
	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/typedapi"
)

var errorlintDefaultAllowed = []errorlint.AllowPair{
	{Err: "io.EOF", Fun: "(*archive/tar.Reader).Next"},
	{Err: "io.EOF", Fun: "(*archive/tar.Reader).Read"},
	{Err: "io.EOF", Fun: "(*bufio.Reader).Discard"},
	{Err: "io.EOF", Fun: "(*bufio.Reader).Peek"},
	{Err: "io.EOF", Fun: "(*bufio.Reader).Read"},
	{Err: "io.EOF", Fun: "(*bufio.Reader).ReadByte"},
	{Err: "io.EOF", Fun: "(*bufio.Reader).ReadBytes"},
	{Err: "io.EOF", Fun: "(*bufio.Reader).ReadLine"},
	{Err: "io.EOF", Fun: "(*bufio.Reader).ReadSlice"},
	{Err: "io.EOF", Fun: "(*bufio.Reader).ReadString"},
	{Err: "io.EOF", Fun: "(*bufio.Scanner).Scan"},
	{Err: "io.EOF", Fun: "(*bytes.Buffer).Read"},
	{Err: "io.EOF", Fun: "(*bytes.Buffer).ReadByte"},
	{Err: "io.EOF", Fun: "(*bytes.Buffer).ReadBytes"},
	{Err: "io.EOF", Fun: "(*bytes.Buffer).ReadRune"},
	{Err: "io.EOF", Fun: "(*bytes.Buffer).ReadString"},
	{Err: "io.EOF", Fun: "(*bytes.Reader).Read"},
	{Err: "io.EOF", Fun: "(*bytes.Reader).ReadAt"},
	{Err: "io.EOF", Fun: "(*bytes.Reader).ReadByte"},
	{Err: "io.EOF", Fun: "(*bytes.Reader).ReadRune"},
	{Err: "io.EOF", Fun: "(*bytes.Reader).ReadString"},
	{Err: "database/sql.ErrNoRows", Fun: "(*database/sql.Row).Scan"},
	{Err: "io.EOF", Fun: "debug/elf.Open"},
	{Err: "io.EOF", Fun: "debug/elf.NewFile"},
	{Err: "io.EOF", Fun: "(io.ReadCloser).Read"},
	{Err: "io.EOF", Fun: "(io.Reader).Read"},
	{Err: "io.EOF", Fun: "(io.ReaderAt).ReadAt"},
	{Err: "io.EOF", Fun: "(*io.LimitedReader).Read"},
	{Err: "io.EOF", Fun: "(*io.SectionReader).Read"},
	{Err: "io.EOF", Fun: "(*io.SectionReader).ReadAt"},
	{Err: "io.ErrClosedPipe", Fun: "(*io.PipeWriter).Write"},
	{Err: "io.EOF", Fun: "io.ReadAtLeast"},
	{Err: "io.ErrShortBuffer", Fun: "io.ReadAtLeast"},
	{Err: "io.ErrUnexpectedEOF", Fun: "io.ReadAtLeast"},
	{Err: "io.EOF", Fun: "io.ReadFull"},
	{Err: "io.ErrUnexpectedEOF", Fun: "io.ReadFull"},
	{Err: "mime.ErrInvalidMediaParameter", Fun: "mime.ParseMediaType"},
	{Err: "net/http.ErrServerClosed", Fun: "(*net/http.Server).ListenAndServe"},
	{Err: "net/http.ErrServerClosed", Fun: "(*net/http.Server).ListenAndServeTLS"},
	{Err: "net/http.ErrServerClosed", Fun: "(*net/http.Server).Serve"},
	{Err: "net/http.ErrServerClosed", Fun: "(*net/http.Server).ServeTLS"},
	{Err: "net/http.ErrServerClosed", Fun: "net/http.ListenAndServe"},
	{Err: "net/http.ErrServerClosed", Fun: "net/http.ListenAndServeTLS"},
	{Err: "net/http.ErrServerClosed", Fun: "net/http.Serve"},
	{Err: "net/http.ErrServerClosed", Fun: "net/http.ServeTLS"},
	{Err: "io.EOF", Fun: "(*os.File).Read"},
	{Err: "io.EOF", Fun: "(*os.File).ReadAt"},
	{Err: "io.EOF", Fun: "(*os.File).ReadDir"},
	{Err: "io.EOF", Fun: "(*os.File).Readdir"},
	{Err: "io.EOF", Fun: "(*os.File).Readdirnames"},
	{Err: "io.EOF", Fun: "(*strings.Reader).Read"},
	{Err: "io.EOF", Fun: "(*strings.Reader).ReadAt"},
	{Err: "io.EOF", Fun: "(*strings.Reader).ReadByte"},
	{Err: "io.EOF", Fun: "(*strings.Reader).ReadRune"},
	{Err: "context.DeadlineExceeded", Fun: "(context.Context).Err"},
	{Err: "context.Canceled", Fun: "(context.Context).Err"},
	{Err: "io.EOF", Fun: "(*encoding/json.Decoder).Decode"},
	{Err: "io.EOF", Fun: "(*encoding/json.Decoder).Token"},
	{Err: "io.EOF", Fun: "(*encoding/json/jsontext.Decoder).ReadToken"},
	{Err: "io.EOF", Fun: "(*encoding/json/jsontext.Decoder).ReadValue"},
	{Err: "io.EOF", Fun: "encoding/json/v2.UnmarshalDecode"},
	{Err: "io.EOF", Fun: "(*encoding/csv.Reader).Read"},
	{Err: "io.EOF", Fun: "(*mime/multipart.Reader).NextPart"},
	{Err: "io.EOF", Fun: "(*mime/multipart.Reader).NextRawPart"},
	{Err: "mime/multipart.ErrMessageTooLarge", Fun: "(*mime/multipart.Reader).ReadForm"},
}

var errorlintDefaultWildcards = []errorlint.AllowPair{
	{Err: "syscall.E", Fun: "syscall."},
	{Err: "golang.org/x/sys/unix.E", Fun: "golang.org/x/sys/unix."},
}

type errorlintAllow struct {
	exact     map[string]map[string]bool
	wildcards []errorlint.AllowPair
}

func newErrorlintAllow(s typedapi.ErrorlintSettings) *errorlintAllow {
	if len(s.AllowedErrors) == 0 && len(s.AllowedErrorsWildcard) == 0 {
		return nil
	}
	a := &errorlintAllow{exact: map[string]map[string]bool{}}
	for _, p := range append(errorlintPairs(s.AllowedErrors), errorlintDefaultAllowed...) {
		if a.exact[p.Err] == nil {
			a.exact[p.Err] = map[string]bool{}
		}
		a.exact[p.Err][p.Fun] = true
	}
	a.wildcards = append(append(a.wildcards, errorlintDefaultWildcards...), errorlintPairs(s.AllowedErrorsWildcard)...)
	return a
}

func (a *errorlintAllow) errAndFunc(err, fun string) bool {
	if a.exact[err][fun] {
		return true
	}
	for _, w := range a.wildcards {
		if strings.HasPrefix(fun, w.Fun) && strings.HasPrefix(err, w.Err) {
			return true
		}
	}
	return false
}

func (a *errorlintAllow) comparison(info *errorlint.TypesInfoExt, x, y ast.Expr) bool {
	var errName string
	var calls []*ast.CallExpr
	for _, expr := range []ast.Expr{x, y} {
		switch t := expr.(type) {
		case *ast.SelectorExpr:
			errName = errorlintSelector(info, t)
		case *ast.Ident:
			calls = errorlintAssigningCalls(info, t, map[types.Object]bool{})
		case *ast.CallExpr:
			calls = append(calls, t)
		}
	}
	if errName == "" || len(calls) == 0 {
		return false
	}
	for _, call := range calls {
		sel, ok := call.Fun.(*ast.SelectorExpr)
		if !ok {
			return false
		}
		name := errorlintSelector(info, sel)
		if s, ok := info.TypesInfo.Selections[sel]; ok {
			name = fmt.Sprintf("(%s).%s", s.Recv(), s.Obj().Name())
		}
		if !a.errAndFunc(errName, name) {
			return false
		}
	}
	return true
}

func (a *errorlintAllow) filter(info *errorlint.TypesInfoExt, lints []analysis.Diagnostic) []analysis.Diagnostic {
	if a == nil {
		return lints
	}
	out := lints[:0]
	for _, d := range lints {
		switch n := errorlintNodeAt(info, d.Pos).(type) {
		case *ast.BinaryExpr:
			if a.comparison(info, n.X, n.Y) {
				continue
			}
		case *ast.CaseClause:
			clause := a.firstDisallowed(info, info.NodeParent[info.NodeParent[n]].(*ast.SwitchStmt))
			if clause == nil {
				continue
			}
			d.Pos = clause.Pos()
		}
		out = append(out, d)
	}
	return out
}

func (a *errorlintAllow) firstDisallowed(info *errorlint.TypesInfoExt, sw *ast.SwitchStmt) *ast.CaseClause {
	for _, stmt := range sw.Body.List {
		clause := stmt.(*ast.CaseClause)
		for _, e := range clause.List {
			if id, ok := e.(*ast.Ident); ok && id.Name == "nil" {
				continue
			}
			if !a.comparison(info, sw.Tag, e) {
				return clause
			}
		}
	}
	return nil
}

func errorlintNodeAt(info *errorlint.TypesInfoExt, pos token.Pos) ast.Node {
	for n := range info.NodeParent {
		switch t := n.(type) {
		case *ast.BinaryExpr:
			if t.Pos() == pos && (t.Op == token.EQL || t.Op == token.NEQ) {
				return t
			}
		case *ast.CaseClause:
			if t.Pos() == pos {
				if sw, ok := info.NodeParent[info.NodeParent[t]].(*ast.SwitchStmt); ok && sw.Tag != nil {
					return t
				}
			}
		}
	}
	return nil
}

func errorlintAssigningCalls(pass *errorlint.TypesInfoExt, subject *ast.Ident, visitedObjects map[types.Object]bool) []*ast.CallExpr {
	if subject.Obj == nil {
		return nil
	}
	sobj := pass.TypesInfo.ObjectOf(subject)

	if visitedObjects[sobj] {
		return nil
	}
	visitedObjects[sobj] = true
	identifiers := []*ast.Ident{}
	for _, ident := range pass.IdentifiersForObject[sobj] {
		if subject.Pos() != ident.Pos() {
			identifiers = append(identifiers, ident)
		}
	}
	var callExprs []*ast.CallExpr
	for _, ident := range identifiers {
		parent := pass.NodeParent[ident]
		switch declT := parent.(type) {
		case *ast.AssignStmt:
			assignment := declT

			assigningExpr := assignment.Rhs[0]
			if len(assignment.Lhs) == len(assignment.Rhs) {
				for i, lhs := range assignment.Lhs {
					if ident, ok := lhs.(*ast.Ident); ok && subject.Name == ident.Name {
						assigningExpr = assignment.Rhs[i]
						break
					}
				}
			}

			switch assignT := assigningExpr.(type) {
			case *ast.CallExpr:
				callExprs = append(callExprs, assignT)
			case *ast.Ident:
				if assignT.Obj == subject.Obj {
					continue
				}
				callExprs = append(callExprs, errorlintAssigningCalls(pass, assignT, visitedObjects)...)
			}
		}
	}
	return callExprs
}

func errorlintSelector(info *errorlint.TypesInfoExt, sel *ast.SelectorExpr) string {
	o := info.TypesInfo.Uses[sel.Sel]
	return fmt.Sprintf("%s.%s", o.Pkg().Path(), o.Name())
}
