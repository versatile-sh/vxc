package spans_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strings"
	"testing"
)

var runMethods = map[string]bool{"Run": true, "Output": true, "CombinedOutput": true, "Start": true}

var startFuncs = map[string]bool{
	"proc.Run": true, "proc.Start": true, "proc.Output": true, "proc.CombinedOutput": true,
	"spawntrace.Run": true, "spawntrace.RunObserved": true,
	"os.StartProcess": true, "syscall.ForkExec": true, "syscall.StartProcess": true,
}

var recordedByCaller = map[string]bool{"spawntrace.Run": true, "spawntrace.RunObserved": true}

func TestEveryChildProcessStartsThroughTheTrace(t *testing.T) {
	root, err := filepath.Abs("..")
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	var files []*ast.File
	err = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			switch d.Name() {
			case "testdata", ".git", "spans":
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		f, err := parser.ParseFile(fset, path, nil, parser.SkipObjectResolution)
		if err != nil {
			return err
		}
		files = append(files, f)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(files) < 30 {
		t.Fatalf("scanned %d files under %s: the walk did not reach the module", len(files), root)
	}
	debugSpans := debugSpanVars(files)
	var found []string
	for _, f := range files {
		for _, decl := range f.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Body == nil || begins(fn.Body) || recordedByCaller[f.Name.Name+"."+fn.Name.Name] {
				continue
			}
			found = append(found, spawnsIn(fset, fn.Body, debugSpans)...)
		}
	}
	if len(found) > 0 {
		t.Fatalf("child processes started outside the span trace (use spans.Run, spans.Output, or spans.Begin then Done in the same function):\n%s", strings.Join(found, "\n"))
	}
}

func spawnsIn(fset *token.FileSet, body *ast.BlockStmt, debugSpans map[string]bool) []string {
	var found []string
	called := map[*ast.CallExpr]bool{}
	ast.Inspect(body, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		if inner, ok := call.Fun.(*ast.CallExpr); ok {
			called[inner] = true
		}
		sel, ok := call.Fun.(*ast.SelectorExpr)
		if !ok {
			return true
		}
		x, _ := sel.X.(*ast.Ident)
		switch {
		case x != nil && startFuncs[x.Name+"."+sel.Sel.Name]:
			found = append(found, fset.Position(call.Pos()).String())
		case len(call.Args) == 0 && runMethods[sel.Sel.Name] && (!called[call] || x == nil || !debugSpans[x.Name]):
			found = append(found, fset.Position(call.Pos()).String())
		}
		return true
	})
	return found
}

func debugSpanVars(files []*ast.File) map[string]bool {
	out := map[string]bool{}
	for _, f := range files {
		for _, decl := range f.Decls {
			gd, ok := decl.(*ast.GenDecl)
			if !ok || gd.Tok != token.VAR {
				continue
			}
			for _, spec := range gd.Specs {
				vs := spec.(*ast.ValueSpec)
				for i, v := range vs.Values {
					call, ok := v.(*ast.CallExpr)
					if !ok {
						continue
					}
					if sel, ok := call.Fun.(*ast.SelectorExpr); ok && sel.Sel.Name == "NewSpan" {
						if pkg, ok := sel.X.(*ast.Ident); ok && pkg.Name == "debug" && i < len(vs.Names) {
							out[vs.Names[i].Name] = true
						}
					}
				}
			}
		}
	}
	return out
}

func begins(body *ast.BlockStmt) bool {
	seen := false
	ast.Inspect(body, func(n ast.Node) bool {
		if sel, ok := n.(*ast.SelectorExpr); ok && sel.Sel.Name == "Begin" {
			if pkg, ok := sel.X.(*ast.Ident); ok && pkg.Name == "spans" {
				seen = true
			}
		}
		return !seen
	})
	return seen
}
