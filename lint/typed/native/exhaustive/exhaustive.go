// Package exhaustive is the exhaustive analyzer of github.com/nishanths/exhaustive v0.18.0, owned by vxc: it reports expression switches, map literals and type switches that miss a member.
package exhaustive

import (
	"errors"
	"fmt"
	"go/ast"
	"go/types"
	"io"
	"os"
	"regexp"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/versatile-sh/vxc/lint/typedapi"
)

var warnings io.Writer = os.Stderr

// Analyzer reports the expression switches, map literals and type switches that miss a member, with the settings of golangci-lint's defaults.
var Analyzer, _ = newAnalyzer(typedapi.ExhaustiveSettings{})

type syntaxElement string

const (
	exprswitch syntaxElement = "switch"
	mapliteral syntaxElement = "mapliteral"
	typeswitch syntaxElement = "typeswitch"
)

type config struct {
	check                 []syntaxElement
	defaultCaseExhaustive bool
	requireDefaultCase    bool
	requireNilCase        bool
	checkEnforceOnly      bool
	packageScopeOnly      bool
	requireIota           bool
	rejectBitwise         bool
	includeTypePatterns   []*regexp.Regexp
	excludeTypePatterns   []*regexp.Regexp
	excludeConstPatterns  []*regexp.Regexp
}

func newAnalyzer(s typedapi.ExhaustiveSettings) (*analysis.Analyzer, error) {
	c, err := newConfig(s)
	if err != nil {
		return nil, err
	}
	enum := enumeratedAnalyzer(enumOptions{
		requirePkgLevel: c.packageScopeOnly,
		requireIota:     c.requireIota,
		rejectBitwise:   c.rejectBitwise,
	})
	return &analysis.Analyzer{
		Name: "exhaustive",
		Doc:  "check that expression switches and type switches are exhaustive",
		Run: func(pass *analysis.Pass) (any, error) {
			return run(pass, &c, enum)
		},
		Requires: []*analysis.Analyzer{
			inspect.Analyzer,
			enum,
			finderAnalyzer,
		},
	}, nil
}

// Configure builds the analyzer from the linters.settings.exhaustive entries of the configuration.
func Configure(m map[string]any) (*analysis.Analyzer, error) {
	s, err := typedapi.DecodeSettings[typedapi.ExhaustiveSettings]("exhaustive", m)
	if err != nil {
		return nil, err
	}
	return newAnalyzer(s)
}

func newConfig(s typedapi.ExhaustiveSettings) (config, error) {
	c := config{
		check:                 []syntaxElement{exprswitch},
		defaultCaseExhaustive: s.DefaultSignifiesExhaustive,
		requireDefaultCase:    s.DefaultCaseRequired,
		requireNilCase:        s.CaseNilRequired,
		checkEnforceOnly:      s.ExplicitExhaustive || s.ExplicitExhaustiveSwitch || s.ExplicitExhaustiveMap,
		packageScopeOnly:      s.PackageScopeOnly,
		requireIota:           s.OnlyIotaConstants,
		rejectBitwise:         s.DisregardConstantsBitwise,
	}
	if len(s.Check) > 0 {
		var elems []syntaxElement
		for _, e := range s.Check {
			if e == "map" {
				_, _ = io.WriteString(warnings, "exhaustive: the value 'map' has been replaced by 'mapliteral'.\n")
				e = "mapliteral"
			}
			if !slices.Contains([]string{"switch", "mapliteral", "typeswitch"}, e) {
				return c, fmt.Errorf("invalid value for flag -check: unknown element %q", e)
			}
			if !slices.Contains(elems, syntaxElement(e)) {
				elems = append(elems, syntaxElement(e))
			}
		}
		c.check = elems
	}
	ignoreConstants := s.IgnoreConstants
	if s.IgnoreEnumMembers != "" {
		ignoreConstants = append(slices.Clone(ignoreConstants), s.IgnoreEnumMembers)
	}
	ignoreTypes := s.IgnoreTypes
	if s.IgnoreEnumTypes != "" {
		ignoreTypes = append(slices.Clone(ignoreTypes), s.IgnoreEnumTypes)
	}
	for _, p := range slices.Concat(ignoreConstants, ignoreTypes, s.OnlyTypes) {
		if _, err := regexp.Compile(p); err != nil {
			return c, err
		}
	}
	for _, p := range ignoreTypes {
		c.excludeTypePatterns = append(c.excludeTypePatterns, regexp.MustCompile(p))
	}
	for _, p := range s.OnlyTypes {
		c.includeTypePatterns = append(c.includeTypePatterns, regexp.MustCompile(p))
	}
	for _, p := range ignoreConstants {
		c.excludeConstPatterns = append(c.excludeConstPatterns, regexp.MustCompile(p))
	}
	warnRenamed(s)
	return c, nil
}

func warnRenamed(s typedapi.ExhaustiveSettings) {
	for _, r := range []struct {
		used     bool
		old, now string
	}{
		{s.ExplicitExhaustiveSwitch, "explicit-exhaustive-switch", "explicit-exhaustive"},
		{s.ExplicitExhaustiveMap, "explicit-exhaustive-map", "explicit-exhaustive"},
		{s.IgnoreEnumMembers != "", "ignore-enum-members", "ignore-constants"},
		{s.IgnoreEnumTypes != "", "ignore-enum-types", "ignore-types"},
	} {
		if r.used {
			fmt.Fprintf(warnings, "exhaustive: the option '%s' has been replaced by '%s'.\n", r.old, r.now)
		}
	}
}

type options struct {
	defaultCaseExhaustive bool
	requireDefaultCase    bool
	requireNilCase        bool
	checkEnforceOnly      bool
	includeTypePatterns   []*regexp.Regexp
	excludeTypePatterns   []*regexp.Regexp
	excludeConstPatterns  []*regexp.Regexp
	enumerated            *analysis.Analyzer
}

func run(pass *analysis.Pass, c *config, enum *analysis.Analyzer) (any, error) {
	opts := &options{
		defaultCaseExhaustive: c.defaultCaseExhaustive,
		requireDefaultCase:    c.requireDefaultCase,
		requireNilCase:        c.requireNilCase,
		checkEnforceOnly:      c.checkEnforceOnly,
		includeTypePatterns:   c.includeTypePatterns,
		excludeTypePatterns:   c.excludeTypePatterns,
		excludeConstPatterns:  c.excludeConstPatterns,
		enumerated:            enum,
	}

	var nodes []ast.Node
	for _, v := range c.check {
		switch v {
		case exprswitch:
			nodes = append(nodes, (*ast.SwitchStmt)(nil))
		case mapliteral:
			nodes = append(nodes, (*ast.CompositeLit)(nil))
		case typeswitch:
			nodes = append(nodes, (*ast.TypeSwitchStmt)(nil))
		}
	}

	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	typeSwitchCh := new(typeSwitchState)

	in.Root().Inspect([]ast.Node{(*ast.File)(nil)}, func(c inspector.Cursor) (descend bool) {
		file := c.Node().(*ast.File)
		if ast.IsGenerated(file) {
			return false
		}
		c.Inspect(nodes, func(c inspector.Cursor) (descend bool) {
			switch n := c.Node().(type) {
			case *ast.SwitchStmt:
				checkExprSwitch(pass, n, switchComments(c, pass.Fset, file.Comments), opts)
			case *ast.CompositeLit:
				checkMapLit(pass, n, compositeLitComments(c, pass.Fset, file.Comments), opts)
			case *ast.TypeSwitchStmt:
				checkTypeSwitch(pass, n, switchComments(c, pass.Fset, file.Comments), typeSwitchCh, opts)
			default:
				panic(fmt.Sprintf("internal error: unexpected node of type %T", n))
			}
			return true
		})
		return true
	})

	return nil, nil
}

type directive int

const (
	dirIgnore directive = iota
	dirEnforce
	dirDefrequire
)

func parseDirectives(groups []*ast.CommentGroup) (map[directive]bool, error) {
	var (
		errConflict = errors.New("conflicting directives")
		result      = make(map[directive]bool)
	)
	for _, g := range groups {
		if g != nil {
			for _, c := range g.List {
				if d, isDirective := ast.ParseDirective(c.Pos(), c.Text); isDirective && d.Tool == "exhaustive" {
					if len(d.Args) != 0 {
						return nil, errors.New("args not allowed")
					}
					switch d.Name {
					case "ignore":
						result[dirIgnore] = true
					case "enforce":
						result[dirEnforce] = true
					case "defrequire=0", "ignore-default-case-required":

						if v, ok := result[dirDefrequire]; ok && v {
							return nil, errConflict
						}
						result[dirDefrequire] = false
					case "defrequire=1", "enforce-default-case-required":

						if v, ok := result[dirDefrequire]; ok && !v {
							return nil, errConflict
						}
						result[dirDefrequire] = true
					default:
						return nil, fmt.Errorf("invalid name %q", d.Name)
					}
				}
			}
		}
	}
	if result[dirIgnore] && result[dirEnforce] {
		return nil, errConflict
	}
	return result, nil
}

func isPkgLevel(obj types.Object) bool {
	return obj.Pkg() != nil && obj.Pkg().Scope().Lookup(obj.Name()) == obj
}

func fullname(obj types.Object) string {
	if !isPkgLevel(obj) {
		panic("not a package-level object")
	}
	var b strings.Builder
	b.WriteString(obj.Pkg().Path())
	b.WriteString(".")
	b.WriteString(obj.Name())
	return b.String()
}

func matchAny(rs []*regexp.Regexp, s string) bool {
	for _, r := range rs {
		if r.MatchString(s) {
			return true
		}
	}
	return false
}
