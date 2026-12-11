package build

import (
	"errors"
	"fmt"
	"go/ast"
	"go/doc"
	"go/token"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

type testFunc struct {
	pkg, name, output string
	unordered         bool
}

type testFuncs struct {
	tests, benchmarks, fuzzTargets, examples []testFunc
	testMain                                 *testFunc
	importTest, needTest                     bool
	importXtest, needXtest                   bool
}

func (t *testFuncs) load(fset *token.FileSet, f *ast.File, pkg string, doImport, seen *bool) error {
	for _, d := range f.Decls {
		n, ok := d.(*ast.FuncDecl)
		if !ok || n.Recv != nil {
			continue
		}
		name := n.Name.Name
		kind := ""
		switch {
		case name == "TestMain" && isTestFunc(n, "T"):
			kind = "T"
		case name == "TestMain":
			if err := checkTestFunc(fset, n, "M"); err != nil {
				return err
			}
			if t.testMain != nil {
				return errors.New("multiple definitions of TestMain")
			}
			t.testMain = &testFunc{pkg: pkg, name: name}
			*doImport, *seen = true, true
			continue
		case isTest(name, "Test"):
			kind = "T"
		case isTest(name, "Benchmark"):
			kind = "B"
		case isTest(name, "Fuzz"):
			kind = "F"
		default:
			continue
		}
		if err := checkTestFunc(fset, n, kind); err != nil {
			return err
		}
		fn := testFunc{pkg: pkg, name: name}
		switch kind {
		case "T":
			t.tests = append(t.tests, fn)
		case "B":
			t.benchmarks = append(t.benchmarks, fn)
		case "F":
			t.fuzzTargets = append(t.fuzzTargets, fn)
		}
		*doImport, *seen = true, true
	}
	ex := doc.Examples(f)
	slices.SortStableFunc(ex, func(a, b *doc.Example) int { return a.Order - b.Order })
	for _, e := range ex {
		*doImport = true
		if e.Output == "" && !e.EmptyOutput {
			continue
		}
		t.examples = append(t.examples, testFunc{pkg: pkg, name: "Example" + e.Name, output: e.Output, unordered: e.Unordered})
		*seen = true
	}
	return nil
}

func isTest(name, prefix string) bool {
	if !strings.HasPrefix(name, prefix) {
		return false
	}
	if len(name) == len(prefix) {
		return true
	}
	r, _ := utf8.DecodeRuneInString(name[len(prefix):])
	return !unicode.IsLower(r)
}

func isTestFunc(fn *ast.FuncDecl, arg string) bool {
	params := fn.Type.Params.List
	if fn.Type.Results != nil && len(fn.Type.Results.List) > 0 || len(params) != 1 || len(params[0].Names) > 1 {
		return false
	}
	ptr, ok := params[0].Type.(*ast.StarExpr)
	if !ok {
		return false
	}
	switch x := ptr.X.(type) {
	case *ast.Ident:
		return x.Name == arg
	case *ast.SelectorExpr:
		return x.Sel.Name == arg
	}
	return false
}

func checkTestFunc(fset *token.FileSet, fn *ast.FuncDecl, arg string) error {
	why := ""
	if !isTestFunc(fn, arg) {
		why = fmt.Sprintf("must be: func %s(%s *testing.%s)", fn.Name.Name, strings.ToLower(arg), arg)
	}
	if fn.Type.TypeParams.NumFields() > 0 {
		why = "test functions cannot have type parameters"
	}
	if why == "" {
		return nil
	}
	return fmt.Errorf("%s: wrong signature for %s, %s", fset.Position(fn.Pos()), fn.Name.Name, why)
}

func testmain(t *testFuncs, importPath, modulePath string) []byte {
	var b strings.Builder
	q := strconv.Quote
	b.WriteString("package main\n\nimport (\n\t\"os\"\n")
	if t.testMain != nil {
		b.WriteString("\t\"reflect\"\n")
	}
	b.WriteString("\t\"testing\"\n\t\"testing/internal/testdeps\"\n")
	alias := func(need bool, name string) string {
		if need {
			return name
		}
		return "_"
	}
	if t.importTest {
		fmt.Fprintf(&b, "\t%s %s\n", alias(t.needTest, "_test"), q(importPath))
	}
	if t.importXtest {
		fmt.Fprintf(&b, "\t%s %s\n", alias(t.needXtest, "_xtest"), q(importPath+"_test"))
	}
	b.WriteString(")\n\n")
	list := func(name, typ string, fns []testFunc) {
		fmt.Fprintf(&b, "var %s = []testing.%s{\n", name, typ)
		for _, f := range fns {
			fmt.Fprintf(&b, "\t{%s, %s.%s},\n", q(f.name), f.pkg, f.name)
		}
		b.WriteString("}\n\n")
	}
	list("tests", "InternalTest", t.tests)
	list("benchmarks", "InternalBenchmark", t.benchmarks)
	list("fuzzTargets", "InternalFuzzTarget", t.fuzzTargets)
	b.WriteString("var examples = []testing.InternalExample{\n")
	for _, e := range t.examples {
		fmt.Fprintf(&b, "\t{%s, %s.%s, %s, %t},\n", q(e.name), e.pkg, e.name, q(e.output), e.unordered)
	}
	b.WriteString("}\n\n")
	if importPath == "command-line-arguments" || strings.HasPrefix(importPath, "_/") {
		importPath = ""
	}
	fmt.Fprintf(&b, "func init() {\n\ttestdeps.ModulePath = %s\n\ttestdeps.ImportPath = %s\n}\n\n", q(modulePath), q(importPath))
	b.WriteString("func main() {\n\tm := testing.MainStart(testdeps.TestDeps{}, tests, benchmarks, fuzzTargets, examples)\n")
	if tm := t.testMain; tm != nil {
		fmt.Fprintf(&b, "\t%s.%s(m)\n\tos.Exit(int(reflect.ValueOf(m).Elem().FieldByName(\"exitCode\").Int()))\n", tm.pkg, tm.name)
	} else {
		b.WriteString("\tos.Exit(m.Run())\n")
	}
	b.WriteString("}\n")
	return []byte(b.String())
}
