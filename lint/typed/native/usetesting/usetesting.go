package usetesting

import (
	"go/ast"
	"go/build"
	"slices"
	"strconv"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/versatile-sh/vxc/lint/typedapi"
)

const (
	chdirName      = "Chdir"
	mkdirTempName  = "MkdirTemp"
	createTempName = "CreateTemp"
	setenvName     = "Setenv"
	tempDirName    = "TempDir"
	backgroundName = "Background"
	todoName       = "TODO"
	contextName    = "Context"
)

const (
	osPkgName      = "os"
	contextPkgName = "context"
	testingPkgName = "testing"
)

// FuncInfo names the testing function that replaces a call and the name of its receiver.
type FuncInfo struct {
	Name    string
	ArgName string
}

type analyzer struct {
	contextBackground bool
	contextTodo       bool
	osChdir           bool
	osMkdirTemp       bool
	osTempDir         bool
	osSetenv          bool
	osCreateTemp      bool

	fieldNames []string
}

// Analyzer reports the uses the hosted usetesting reports with its default settings.
var Analyzer = New(typedapi.UsetestingSettings{})

// New returns the analyzer for the linters.settings.usetesting keys, with the defaults of the hosted wrapper.
func New(s typedapi.UsetestingSettings) *analysis.Analyzer {
	l := &analyzer{
		contextBackground: s.ContextBackground,
		contextTodo:       s.ContextTodo,
		osChdir:           orTrue(s.OSChdir),
		osMkdirTemp:       orTrue(s.OSMkdirTemp),
		osSetenv:          orTrue(s.OSSetenv),
		osTempDir:         s.OSTempDir,
		osCreateTemp:      orTrue(s.OSCreateTemp),
		fieldNames:        []string{chdirName, mkdirTempName, tempDirName, setenvName, backgroundName, todoName, createTempName},
	}

	return &analysis.Analyzer{
		Name:     "usetesting",
		Doc:      "Reports uses of functions with replacement inside the testing package.",
		Requires: []*analysis.Analyzer{inspect.Analyzer},
		Run:      l.run,
	}
}

func orTrue(p *bool) bool {
	if p == nil {
		return true
	}
	return *p
}

func (a *analyzer) run(pass *analysis.Pass) (any, error) {
	if !a.contextBackground && !a.contextTodo && !a.osChdir && !a.osMkdirTemp && !a.osSetenv && !a.osTempDir && !a.osCreateTemp {
		return nil, nil
	}

	geGo124 := a.isGoSupported(pass)

	insp, ok := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	if !ok {
		return nil, nil
	}

	nodeFilter := []ast.Node{
		(*ast.FuncDecl)(nil),
		(*ast.FuncLit)(nil),
	}

	insp.WithStack(nodeFilter, func(node ast.Node, push bool, stack []ast.Node) (proceed bool) {
		if !push {
			return false
		}

		switch fn := node.(type) {
		case *ast.FuncDecl:
			a.checkFunc(pass, fn.Type, fn.Body, fn.Name.Name, geGo124)

		case *ast.FuncLit:
			if hasParentFunc(stack) {
				return true
			}

			a.checkFunc(pass, fn.Type, fn.Body, "anonymous function", geGo124)
		}

		return true
	})

	return nil, nil
}

func (a *analyzer) checkFunc(pass *analysis.Pass, ft *ast.FuncType, block *ast.BlockStmt, fnName string, geGo124 bool) {
	if len(ft.Params.List) < 1 {
		return
	}

	fnInfo := checkTestFunctionSignature(ft.Params.List[0], fnName)
	if fnInfo == nil {
		return
	}

	if block == nil {
		return
	}

	ast.Inspect(block, func(n ast.Node) bool {
		switch v := n.(type) {
		case *ast.SelectorExpr:
			return !a.reportSelector(pass, v, fnInfo, geGo124)

		case *ast.Ident:
			return !a.reportIdent(pass, v, fnInfo, geGo124)

		case *ast.CallExpr:
			return !a.reportCallExpr(pass, v, fnInfo)
		}

		return true
	})
}

func (a *analyzer) isGoSupported(pass *analysis.Pass) bool {
	if !slices.Contains(build.Default.ReleaseTags, "go1.22") {
		return false
	}

	pkgVersion := pass.Pkg.GoVersion()
	if pkgVersion == "" {
		return true
	}

	raw := strings.TrimPrefix(pkgVersion, "go")

	idx := strings.IndexFunc(raw, func(r rune) bool {
		return (r < '0' || r > '9') && r != '.'
	})

	if idx != -1 {
		raw = raw[:idx]
	}

	vParts := strings.Split(raw, ".")

	v, err := strconv.Atoi(strings.Join(vParts[:2], ""))
	if err != nil {
		v = 116
	}

	return v >= 124
}

func hasParentFunc(stack []ast.Node) bool {
	const skipSelf = 2

	for i := len(stack) - skipSelf; i > 0; i-- {
		s := stack[i]

		switch fn := s.(type) {
		case *ast.FuncDecl:
			if len(fn.Type.Params.List) < 1 {
				continue
			}

			if checkTestFunctionSignature(fn.Type.Params.List[0], fn.Name.Name) != nil {
				return true
			}

		case *ast.FuncLit:
			if len(fn.Type.Params.List) < 1 {
				continue
			}

			if checkTestFunctionSignature(fn.Type.Params.List[0], "anonymous function") != nil {
				return true
			}
		}
	}

	return false
}

func checkTestFunctionSignature(arg *ast.Field, fnName string) *FuncInfo {
	switch at := arg.Type.(type) {
	case *ast.StarExpr:
		if se, ok := at.X.(*ast.SelectorExpr); ok {
			return createFuncInfo(arg, "<t/b>", se, testingPkgName, fnName, "T", "B")
		}

	case *ast.SelectorExpr:
		return createFuncInfo(arg, "tb", at, testingPkgName, fnName, "TB")
	}

	return nil
}

func createFuncInfo(arg *ast.Field, defaultName string, se *ast.SelectorExpr, pkgName, fnName string, selectorNames ...string) *FuncInfo {
	ok := checkSelectorName(se, pkgName, selectorNames...)
	if !ok {
		return nil
	}

	return &FuncInfo{
		Name:    fnName,
		ArgName: getTestArgName(arg, defaultName),
	}
}

func checkSelectorName(se *ast.SelectorExpr, pkgName string, selectorNames ...string) bool {
	if ident, ok := se.X.(*ast.Ident); ok {
		return pkgName == ident.Name && slices.Contains(selectorNames, se.Sel.Name)
	}

	return false
}

func getTestArgName(arg *ast.Field, defaultName string) string {
	if len(arg.Names) > 0 && arg.Names[0].Name != "_" {
		return arg.Names[0].Name
	}

	return defaultName
}

// Configure builds the analyzer for the linters.settings.usetesting keys.
func Configure(m map[string]any) (*analysis.Analyzer, error) {
	s, err := typedapi.DecodeSettings[typedapi.UsetestingSettings]("usetesting", m)
	if err != nil {
		return nil, err
	}
	return New(s), nil
}
