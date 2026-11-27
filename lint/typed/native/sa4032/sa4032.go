// Package sa4032 is staticcheck's SA4032: runtime.GOOS or runtime.GOARCH compared with a value the file's build
// constraints rule out.
package sa4032

import (
	"fmt"
	"go/ast"
	"go/build/constraint"
	"go/constant"
	"go/token"
	"path/filepath"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/check"

	"github.com/versatile-sh/vxc/lint/rule"
)

// Analyzer reports runtime.GOOS == "x" and runtime.GOARCH != "y" that the build constraints of the file make
// impossible.
var Analyzer = rule.Typed{
	Name: "SA4032",
	Doc:  "Comparing runtime.GOOS or runtime.GOARCH against impossible value",
	URL:  "https://staticcheck.dev/docs/checks/#SA4032",
	Run:  run,
}.Analyzer()

func knownGOOS(s string) bool {
	switch s {
	case "aix", "android", "darwin", "dragonfly", "freebsd", "hurd", "illumos", "ios", "js", "linux", "netbsd", "openbsd",
		"plan9", "solaris", "wasip1", "windows":
		return true
	}
	return false
}

func knownGOARCH(s string) bool {
	switch s {
	case "386", "amd64", "arm", "arm64", "loong64", "mips", "mipsle", "mips64", "mips64le", "ppc64", "ppc64le", "riscv64",
		"s390x", "sparc64", "wasm":
		return true
	}
	return false
}

func wanted(name string) bool { return name == "runtime.GOOS" || name == "runtime.GOARCH" }

func comparison(pass *analysis.Pass, n ast.Node) (symbol, value string, ok bool) {
	e, isExpr := n.(ast.Expr)
	if !isExpr {
		return "", "", false
	}
	bin, isBin := ast.Unparen(e).(*ast.BinaryExpr)
	if !isBin || bin.Op != token.EQL && bin.Op != token.NEQ {
		return "", "", false
	}
	if _, isSym := symbolic(ast.Unparen(bin.X)); !isSym {
		return "", "", false
	}
	symbol, _ = check.Symbol(pass.TypesInfo, bin.X, wanted)
	if !wanted(symbol) {
		return "", "", false
	}
	lit, isLit := ast.Unparen(bin.Y).(*ast.BasicLit)
	if !isLit || lit.Kind != token.STRING {
		return "", "", false
	}
	return symbol, constant.StringVal(pass.TypesInfo.Types[lit].Value), true
}

func symbolic(e ast.Expr) (ast.Expr, bool) {
	switch x := e.(type) {
	case *ast.Ident, *ast.SelectorExpr:
		return x, true
	case *ast.IndexExpr:
		return x, isBase(x.X)
	case *ast.IndexListExpr:
		return x, isBase(x.X)
	}
	return nil, false
}

func isBase(e ast.Expr) bool {
	switch ast.Unparen(e).(type) {
	case *ast.Ident, *ast.SelectorExpr:
		return true
	}
	return false
}

func run(pass *rule.Pass) error {
	if pass.Pkg.Path() == "runtime" || !check.Visible(pass.Analysis(), "runtime") {
		return nil
	}
	for _, f := range pass.Files {
		expr, ok := buildConstraints(pass.Analysis(), f)
		if !ok {
			continue
		}
		ast.Inspect(f, func(n ast.Node) bool {
			symbol, value, ok := comparison(pass.Analysis(), n)
			if !ok {
				return true
			}
			if symbol == "runtime.GOOS" {
				if !knownGOOS(value) {
					return true
				}
				if sat, ok := validateGOOSComparison(expr, value); ok && !sat {
					pass.Report(rule.Diagnostic{Pos: n.Pos(), End: n.End(), Message: fmt.Sprintf("due to the file's build constraints, runtime.GOOS will never equal %q", value)})
				}
				return true
			}
			if !knownGOARCH(value) {
				return true
			}
			if sat, ok := validateGOARCHComparison(expr, value); ok && !sat {
				pass.Report(rule.Diagnostic{Pos: n.Pos(), End: n.End(), Message: fmt.Sprintf("due to the file's build constraints, runtime.GOARCH will never equal %q", value)})
			}
			return true
		})
	}
	return nil
}

func buildConstraints(pass *analysis.Pass, f *ast.File) (constraint.Expr, bool) {
	var expr constraint.Expr
	for _, cmt := range f.Comments {
		if len(cmt.List) == 0 {
			continue
		}
		for _, el := range cmt.List {
			if el.Pos() > f.Package {
				break
			}
			if line := el.Text; strings.HasPrefix(line, "//go:build") {
				var err error
				expr, err = constraint.Parse(line)
				if err != nil {
					expr = nil
				}
				break
			}
		}
	}

	name := pass.Fset.PositionFor(f.Pos(), false).Filename
	oexpr := constraintsFromName(name)
	if oexpr != nil {
		if expr == nil {
			expr = oexpr
		} else {
			expr = &constraint.AndExpr{X: expr, Y: oexpr}
		}
	}

	return expr, expr != nil
}

func constraintsFromName(name string) constraint.Expr {
	name = filepath.Base(name)
	name = strings.TrimSuffix(name, ".go")
	name = strings.TrimSuffix(name, "_test")
	var goos, goarch string
	switch strings.Count(name, "_") {
	case 0:
	case 1:
		_, c, _ := strings.Cut(name, "_")
		if knownGOOS(c) {
			goos = c
		} else if knownGOARCH(c) {
			goarch = c
		}
	default:
		n := strings.LastIndex(name, "_")
		if knownGOOS(name[n+1:]) {
			goos = name[n+1:]
		} else if knownGOARCH(name[n+1:]) {
			goarch = name[n+1:]
			_, c, _ := strings.Cut(name[:n], "_")
			if knownGOOS(c) {
				goos = c
			}
		}
	}

	var expr constraint.Expr
	if goos != "" {
		expr = &constraint.TagExpr{Tag: goos}
	}
	if goarch != "" {
		if expr == nil {
			expr = &constraint.TagExpr{Tag: goarch}
		} else {
			expr = &constraint.AndExpr{X: expr, Y: &constraint.TagExpr{Tag: goarch}}
		}
	}
	return expr
}

func validateGOOSComparison(expr constraint.Expr, goos string) (sat bool, didCheck bool) {
	matchGoosTag := func(tag string, goos string) (ok bool, goosTag bool) {
		switch tag {
		case "aix",
			"android",
			"dragonfly",
			"freebsd",
			"hurd",
			"illumos",
			"ios",
			"js",
			"netbsd",
			"openbsd",
			"plan9",
			"wasip1",
			"windows":
			return goos == tag, true
		case "darwin":
			return (goos == "darwin" || goos == "ios"), true
		case "linux":
			return (goos == "linux" || goos == "android"), true
		case "solaris":
			return (goos == "solaris" || goos == "illumos"), true
		case "unix":
			return (goos == "aix" ||
				goos == "android" ||
				goos == "darwin" ||
				goos == "dragonfly" ||
				goos == "freebsd" ||
				goos == "hurd" ||
				goos == "illumos" ||
				goos == "ios" ||
				goos == "linux" ||
				goos == "netbsd" ||
				goos == "openbsd" ||
				goos == "solaris"), true
		default:
			return false, false
		}
	}

	return validateTagComparison(expr, func(tag string) (matched bool, special bool) {
		return matchGoosTag(tag, goos)
	})
}

func validateGOARCHComparison(expr constraint.Expr, goarch string) (sat bool, didCheck bool) {
	matchGoarchTag := func(tag string, goarch string) (ok bool, goosTag bool) {
		switch tag {
		case "386",
			"amd64",
			"arm",
			"arm64",
			"loong64",
			"mips",
			"mipsle",
			"mips64",
			"mips64le",
			"ppc64",
			"ppc64le",
			"riscv64",
			"s390x",
			"sparc64",
			"wasm":
			return goarch == tag, true
		default:
			return false, false
		}
	}

	return validateTagComparison(expr, func(tag string) (matched bool, special bool) {
		return matchGoarchTag(tag, goarch)
	})
}

func validateTagComparison(expr constraint.Expr, matchSpecialTag func(tag string) (matched bool, special bool)) (sat bool, didCheck bool) {
	otherTags := map[string]int{}
	b := expr.Eval(func(tag string) bool {
		ok, special := matchSpecialTag(tag)
		if !special {
			if _, ok := otherTags[tag]; !ok {
				otherTags[tag] = len(otherTags)
			}
		}
		return ok
	})

	if b || len(otherTags) == 0 {
		return b, true
	}

	if len(otherTags) > 10 {
		return false, false
	}

	for bits := 0; bits < 1<<len(otherTags); bits++ {
		b := expr.Eval(func(tag string) bool {
			ok, special := matchSpecialTag(tag)
			if special {
				return ok
			}
			return bits&(1<<otherTags[tag]) != 0
		})
		if b {
			return true, true
		}
	}

	return false, true
}
