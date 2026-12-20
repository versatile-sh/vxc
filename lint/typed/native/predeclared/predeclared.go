// Package predeclared is the predeclared linter of github.com/nishanths/predeclared v0.4.0, owned by vxc: comments
// stripped, imports on vxc's copies.
package predeclared

import (
	"errors"
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"
)

var predeclaredNames = func() map[string]struct{} {
	result := make(map[string]struct{})
	for _, name := range types.Universe.Names() {
		result[name] = struct{}{}
	}
	return result
}()

var (
	fModes    = modeSet{shadow}
	fIgnore   = ""
	fPkgLevel = false
	fField    = false
)

func resetFlags() {
	fModes = modeSet{shadow}
	fIgnore = ""
	fPkgLevel = false
	fField = false
}

func setup() bool {
	Analyzer.Flags.Var(&fModes, "mode", "select the categories of issues to report, subset of the letters in \"ds\"")
	Analyzer.Flags.StringVar(&fIgnore, "ignore", fIgnore, "ignore these predeclared identifiers, comma-separated list")
	Analyzer.Flags.BoolVar(&fPkgLevel, "pkglevel", fPkgLevel, "only analyze identifiers whose scope is package block or file block")
	Analyzer.Flags.BoolVar(&fField, "q", fField, "analyze fields and method names")
	return true
}

// Analyzer reports declarations that use predeclared names.
var Analyzer = &analysis.Analyzer{
	Name: "predeclared",
	Doc:  "find declarations that shadow Go's predeclared identifiers",
	Run:  run,
}

type modeSet []mode

func (m *modeSet) String() string {
	var buf strings.Builder
	for _, v := range *m {
		buf.WriteRune(rune(v))
	}
	return buf.String()
}

func (m *modeSet) Set(arg string) error {
	if arg == "" {
		return errors.New("empty string")
	}
	for _, letter := range arg {
		switch v := mode(letter); v {
		case declare, shadow:
			if !slices.Contains(*m, v) {
				*m = append(*m, v)
			}
		default:
			return fmt.Errorf("invalid letter %c", v)
		}
	}
	slices.Sort(*m)
	return nil
}

type mode rune

const (
	declare mode = 'd'
	shadow  mode = 's'
)

func modeMessage(m mode) string {
	switch m {
	case declare:
		return "same name as predeclared identifier"
	case shadow:
		return "shadows predeclared identifier"
	default:
		panic(fmt.Sprintf("internal error: unknown mode %v", m))
	}
}

func run(pass *analysis.Pass) (any, error) {
	ignore := make(map[string]struct{})
	if fIgnore != "" {
		for name := range strings.SplitSeq(fIgnore, ",") {
			ignore[strings.TrimSpace(name)] = struct{}{}
		}
	}

	cfg := config{
		modes:        fModes,
		topLevelOnly: fPkgLevel,
		checkFields:  fField,
		ignore:       ignore,
	}

	for _, file := range pass.Files {
		check(pass, &cfg, file)
	}
	return nil, nil
}

type config struct {
	modes        []mode
	topLevelOnly bool
	checkFields  bool
	ignore       map[string]struct{}
}

func shadowsPredeclared(obj types.Object) bool {
	u := types.Universe.Lookup(obj.Name())
	if u == nil {
		return false
	}

	var c types.Object
	s := obj.Parent()

	for {
		_, c = s.LookupParent(obj.Name(), obj.Pos())
		if obj != c || s == nil {
			break
		}
		s = s.Parent()
	}

	return c == u
}

type reportedKey struct {
	pos  token.Pos
	name string
}

func check(pass *analysis.Pass, cfg *config, file *ast.File) {
	reported := make(map[mode]map[reportedKey]bool)
	for _, mode := range cfg.modes {
		reported[mode] = make(map[reportedKey]bool)
	}

	reportAtMostOnce := func(mode mode, pos token.Pos, name string) {
		if reported[mode][reportedKey{pos, name}] {
			return
		}
		pass.Reportf(pos, "%s: %s", name, modeMessage(mode))
		reported[mode][reportedKey{pos, name}] = true
	}

	for n := range ast.Preorder(file) {
		switch x := n.(type) {
		case *ast.Ident:
			if obj, _ := pass.TypesInfo.Defs[x]; obj != nil {
				handleObject(obj, cfg, reportAtMostOnce)
			}
		case *ast.ImportSpec, *ast.CaseClause:
			if obj, _ := pass.TypesInfo.Implicits[x]; obj != nil {
				handleObject(obj, cfg, reportAtMostOnce)
			}
		}
	}
}

func isTopLevel(obj types.Object) bool {
	switch obj := obj.(type) {
	case *types.PkgName:
		return obj.Name() != "."
	default:
		return isPkgLevel(obj)
	}
}

func isPkgLevel(obj types.Object) bool {
	return obj.Pkg() != nil && obj.Pkg().Scope().Lookup(obj.Name()) == obj
}

func handleObject(obj types.Object, cfg *config, report func(mode, token.Pos, string)) {
	if _, ok := cfg.ignore[obj.Name()]; ok {
		return
	}

	if _, ok := predeclaredNames[obj.Name()]; !ok {
		return
	}

	if cfg.topLevelOnly && !isTopLevel(obj) {
		return
	}

	for _, mode := range cfg.modes {
		switch mode {
		case declare:
			switch obj := obj.(type) {
			case *types.Var:
				if obj.IsField() && !cfg.checkFields {
					continue
				}
			case *types.Func:
				if obj.Signature().Recv() != nil && !cfg.checkFields {
					continue
				}
			}
		case shadow:
			switch obj := obj.(type) {
			case *types.Label:
				continue
			case *types.Var:
				if obj.IsField() {
					continue
				}
			case *types.Func:
				if obj.Signature().Recv() != nil {
					continue
				}
			}
			if !shadowsPredeclared(obj) {
				continue
			}
		}
		report(mode, obj.Pos(), obj.Name())
	}
}

var _ = setup()
