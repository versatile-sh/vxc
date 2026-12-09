// Code generated from golang.org/x/tools@v0.53.0/go/analysis/passes/ctrlflow/ctrlflow.go; DO NOT EDIT.

// Copyright 2018 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ctrlflow

import (
	"go/ast"
	"go/types"
	"log"
	"reflect"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/typeutil"
	"github.com/versatile-sh/vxc/lint/typed/native/internal/xtools/typesinternal"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/cfg"
)

var Analyzer = &analysis.Analyzer{
	Name:       "ctrlflow",
	Doc:        "build a control-flow graph",
	URL:        "https://pkg.go.dev/golang.org/x/tools/go/analysis/passes/ctrlflow",
	Run:        run,
	ResultType: reflect.TypeFor[*CFGs](),
	FactTypes:  []analysis.Fact{new(noReturn)},
	Requires:   []*analysis.Analyzer{inspect.Analyzer},
}

type noReturn = nativeNoReturn

type nativeNoReturn struct{}

func (*noReturn) AFact() {}

func (*noReturn) String() string { return "noReturn" }

type CFGs struct {
	defs      map[*ast.Ident]types.Object
	funcDecls map[*types.Func]*declInfo
	funcLits  map[*ast.FuncLit]*litInfo
	noReturn  map[*types.Func]bool
	pass      *analysis.Pass
}

func (c *CFGs) NoReturn(fn *types.Func) bool {
	return c.noReturn[fn]
}

type declInfo struct {
	decl    *ast.FuncDecl
	cfg     *cfg.CFG
	started bool
}

type litInfo struct {
	cfg      *cfg.CFG
	noReturn bool
}

func (c *CFGs) FuncDecl(decl *ast.FuncDecl) *cfg.CFG {
	if decl.Body == nil {
		return nil
	}
	fn := c.defs[decl.Name].(*types.Func)
	return c.funcDecls[fn].cfg
}

func (c *CFGs) FuncLit(lit *ast.FuncLit) *cfg.CFG {
	return c.funcLits[lit].cfg
}

func run(pass *analysis.Pass) (any, error) {
	inspect := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)

	funcDecls := make(map[*types.Func]*declInfo)
	funcLits := make(map[*ast.FuncLit]*litInfo)

	var decls []*types.Func
	var lits []*ast.FuncLit

	nodeFilter := []ast.Node{
		(*ast.FuncDecl)(nil),
		(*ast.FuncLit)(nil),
	}
	inspect.Preorder(nodeFilter, func(n ast.Node) {
		switch n := n.(type) {
		case *ast.FuncDecl:
			if fn, ok := pass.TypesInfo.Defs[n.Name].(*types.Func); ok {
				funcDecls[fn] = &declInfo{decl: n}
				decls = append(decls, fn)
			}
		case *ast.FuncLit:
			funcLits[n] = new(litInfo)
			lits = append(lits, n)
		}
	})

	c := &CFGs{
		defs:      pass.TypesInfo.Defs,
		funcDecls: funcDecls,
		funcLits:  funcLits,
		noReturn:  make(map[*types.Func]bool),
		pass:      pass,
	}

	for _, fn := range decls {
		c.buildDecl(fn, funcDecls[fn])
	}

	for _, lit := range lits {
		li := funcLits[lit]
		if li.cfg == nil {
			li.cfg = cfg.New(lit.Body, c.callMayReturn)
			if li.cfg.NoReturn() {
				li.noReturn = true
			}
		}
	}

	c.pass = nil

	return c, nil
}

func (c *CFGs) buildDecl(fn *types.Func, di *declInfo) {

	if di.started {
		return
	}
	di.started = true

	noreturn, known := knownIntrinsic(fn)
	if !known {
		if di.decl.Body != nil {
			di.cfg = cfg.New(di.decl.Body, c.callMayReturn)
			if di.cfg.NoReturn() {
				noreturn = true
			}
		}
	}
	if noreturn {
		c.pass.ExportObjectFact(fn, new(noReturn))
		c.noReturn[fn] = true
	}

	if false {
		log.Printf("CFG for %s:\n%s (noreturn=%t)\n", fn, di.cfg.Format(c.pass.Fset), noreturn)
	}
}

func (c *CFGs) callMayReturn(call *ast.CallExpr) (r bool) {
	if id, ok := call.Fun.(*ast.Ident); ok && c.pass.TypesInfo.Uses[id] == panicBuiltin {
		return false
	}

	fn := typeutil.StaticCallee(c.pass.TypesInfo, call)
	if fn == nil {
		return true
	}

	if di, ok := c.funcDecls[fn]; ok {
		c.buildDecl(fn, di)
		return !c.noReturn[fn]
	}

	if c.pass.ImportObjectFact(fn, new(noReturn)) {
		c.noReturn[fn] = true
		return false
	}

	return true
}

var panicBuiltin = types.Universe.Lookup("panic").(*types.Builtin)

func knownIntrinsic(fn *types.Func) (noreturn, known bool) {

	if typesinternal.IsFunctionNamed(fn, "syscall", "Exit", "ExitProcess", "ExitThread") ||
		typesinternal.IsFunctionNamed(fn, "runtime", "Goexit", "fatalthrow", "fatalpanic", "exit") ||
		typesinternal.IsMethodNamed(fn, "go.uber.org/zap", "Logger", "Fatal", "Panic") ||
		typesinternal.IsMethodNamed(fn, "go.uber.org/zap", "SugaredLogger", "Fatal", "Fatalw", "Fatalf", "Panic", "Panicw", "Panicf") ||
		typesinternal.IsMethodNamed(fn, "github.com/sirupsen/logrus", "Logger", "Exit", "Panic", "Panicf", "Panicln") ||
		typesinternal.IsMethodNamed(fn, "github.com/sirupsen/logrus", "Entry", "Panicf", "Panicln") ||
		typesinternal.IsFunctionNamed(fn, "k8s.io/klog", "Exit", "ExitDepth", "Exitf", "Exitln", "Fatal", "FatalDepth", "Fatalf", "Fatalln") ||
		typesinternal.IsFunctionNamed(fn, "k8s.io/klog/v2", "Exit", "ExitDepth", "Exitf", "Exitln", "Fatal", "FatalDepth", "Fatalf", "Fatalln") {
		return true, true
	}

	if typesinternal.IsFunctionNamed(fn, "internal/abi", "EscapeNonString") ||
		typesinternal.IsFunctionNamed(fn, "hash/maphash", "Comparable") {
		return false, true
	}

	return
}
