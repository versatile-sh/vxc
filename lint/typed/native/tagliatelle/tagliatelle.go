// Package tagliatelle is vxc's port of the tagliatelle linter (github.com/ldez/tagliatelle v0.8.0, Apache-2.0), with
// golangci-lint 2.15.0's settings: struct tags must use the case their rule names.
package tagliatelle

import (
	"encoding/json"
	"errors"
	"fmt"
	"go/ast"
	"maps"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/versatile-sh/vxc/lint/typedapi"
)

type base struct {
	rules         map[string]string
	extendedRules map[string]typedapi.TagliatelleExtendedRule
	useFieldName  bool
	ignoredFields []string
	ignore        bool
}

type rule struct {
	key     string
	name    string
	convert func(string) string
	err     error
}

type compiled struct {
	empty         bool
	ignore        bool
	useFieldName  bool
	ignoredFields []string
	rules         []rule
}

type override struct {
	pkg string
	cfg compiled
}

type checker struct {
	base      compiled
	overrides []override
}

var defaultRules = map[string]string{
	"json":   "camel",
	"yaml":   "camel",
	"header": "header",
}

// Analyzer is tagliatelle with golangci-lint's default settings.
var Analyzer = New(typedapi.TagliatelleSettings{})

// New returns the analyzer for the given settings: the default json and yaml rules, the rules and overrides of the
// settings, and no report when the settings leave every rule out.
func New(s typedapi.TagliatelleSettings) *analysis.Analyzer {
	c := build(s)
	return &analysis.Analyzer{
		Name: "tagliatelle",
		Doc:  "Checks the struct tags.",
		Run: func(pass *analysis.Pass) (any, error) {
			if c.base.empty && len(c.overrides) == 0 {
				return nil, nil
			}
			return nil, c.run(pass)
		},
		Requires: []*analysis.Analyzer{inspect.Analyzer},
	}
}

// Configure builds the analyzer from a linters.settings.tagliatelle entry.
func Configure(m map[string]any) (*analysis.Analyzer, error) {
	s, err := typedapi.DecodeSettings[typedapi.TagliatelleSettings]("tagliatelle", m)
	if err != nil {
		return nil, err
	}
	return New(s), nil
}

func build(s typedapi.TagliatelleSettings) checker {
	rules := maps.Clone(defaultRules)
	maps.Copy(rules, s.Case.Rules)
	def := base{
		rules:         rules,
		extendedRules: extendedRules(s.Case.ExtendedRules),
		useFieldName:  s.Case.UseFieldName,
		ignoredFields: s.Case.IgnoredFields,
	}
	c := checker{base: compile(def)}
	for _, o := range s.Case.Overrides {
		ob := base{useFieldName: o.UseFieldName, ignore: o.Ignore}
		if len(o.IgnoredFields) == 0 {
			ob.ignoredFields = slices.Clone(def.ignoredFields)
		} else {
			ob.ignoredFields = o.IgnoredFields
		}
		ob.rules = maps.Clone(def.rules)
		maps.Copy(ob.rules, o.Rules)
		ob.extendedRules = maps.Clone(def.extendedRules)
		maps.Copy(ob.extendedRules, extendedRules(o.ExtendedRules))
		c.overrides = append(c.overrides, override{pkg: o.Package, cfg: compile(ob)})
	}
	return c
}

func compile(b base) compiled {
	out := compiled{
		empty:         len(b.rules) == 0 && len(b.extendedRules) == 0,
		ignore:        b.ignore,
		useFieldName:  b.useFieldName,
		ignoredFields: b.ignoredFields,
	}
	for _, k := range slices.Sorted(maps.Keys(b.extendedRules)) {
		ext := b.extendedRules[k]
		conv, err := ruleToConverter(ext)
		out.rules = append(out.rules, rule{key: k, name: ext.Case, convert: conv, err: err})
	}
	for _, k := range slices.Sorted(maps.Keys(b.rules)) {
		if _, ok := b.extendedRules[k]; ok {
			continue
		}
		conv, err := getSimpleConverter(b.rules[k])
		out.rules = append(out.rules, rule{key: k, name: b.rules[k], convert: conv, err: err})
	}
	return out
}

func extendedRules(src map[string]typedapi.TagliatelleExtendedRule) map[string]typedapi.TagliatelleExtendedRule {
	out := make(map[string]typedapi.TagliatelleExtendedRule, len(src))
	for k, v := range src {
		initialisms := make(map[string]bool, len(v.InitialismOverrides))
		for ki, vi := range v.InitialismOverrides {
			initialisms[strings.ToUpper(ki)] = vi
		}
		v.InitialismOverrides = initialisms
		out[k] = v
	}
	return out
}

func (c checker) run(pass *analysis.Pass) error {
	isp, ok := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	if !ok {
		return errors.New("missing inspect analyzer")
	}

	cfg := c.base
	if pass.Module != nil {
		cfg = c.forPackage(pass.Module.Path, pass.Pkg.Path())
	}
	if cfg.ignore {
		return nil
	}

	isp.Preorder([]ast.Node{(*ast.StructType)(nil)}, func(n ast.Node) {
		node, ok := n.(*ast.StructType)
		if !ok {
			return
		}
		for _, field := range node.Fields.List {
			analyze(pass, cfg, node, field)
		}
	})
	return nil
}

func (c checker) forPackage(modPath, pkgPath string) compiled {
	chosen, bestKey := c.base, ""
	for _, o := range c.overrides {
		key := path.Join(modPath, o.pkg)
		if filepath.Base(modPath) == o.pkg {
			key = modPath
		}
		if strings.HasPrefix(pkgPath, key) && len(key) >= len(bestKey) {
			chosen, bestKey = o.cfg, key
		}
	}
	return chosen
}

func analyze(pass *analysis.Pass, cfg compiled, n *ast.StructType, field *ast.Field) {
	if n.Fields == nil || n.Fields.NumFields() < 1 {
		return
	}
	if field.Tag == nil {
		return
	}

	fieldName, err := getFieldName(field)
	if err != nil {
		pass.Reportf(n.Pos(), "unable to get field name: %v", err)
		return
	}

	if slices.Contains(cfg.ignoredFields, fieldName) {
		return
	}

	for _, r := range cfg.rules {
		report(pass, cfg, r, fieldName, n, field)
	}
}

func report(pass *analysis.Pass, cfg compiled, r rule, fieldName string, n *ast.StructType, field *ast.Field) {
	if r.name == "" {
		return
	}

	value, flags, ok := lookupTagValue(field.Tag, r.key)
	if !ok {
		return
	}
	if value == "-" {
		return
	}
	if r.key == "xml" && strings.ContainsAny(value, ">:") {
		return
	}
	if r.key == "json" && slices.Contains(flags, "embed") {
		return
	}
	if slices.Contains(flags, "inline") {
		return
	}

	if value == "" {
		value = fieldName
	}

	if r.err != nil {
		pass.Reportf(n.Pos(), "%s(%s): %v", r.key, r.name, r.err)
		return
	}

	expected := value
	if cfg.useFieldName {
		expected = fieldName
	}

	if want := r.convert(expected); value != want {
		pass.Reportf(field.Tag.Pos(), "%s(%s): got '%s' want '%s'", r.key, r.name, value, want)
	}
}

func getFieldName(field *ast.Field) (string, error) {
	var name string
	for _, n := range field.Names {
		if n.Name != "" {
			name = n.Name
		}
	}
	if name != "" {
		return name, nil
	}
	return getTypeName(field.Type)
}

func getTypeName(exp ast.Expr) (string, error) {
	switch typ := exp.(type) {
	case *ast.Ident:
		return typ.Name, nil
	case *ast.StarExpr:
		return getTypeName(typ.X)
	case *ast.SelectorExpr:
		return getTypeName(typ.Sel)
	default:
		bytes, _ := json.Marshal(exp)
		return "", fmt.Errorf("unexpected error: type %T: %s", typ, string(bytes))
	}
}

func lookupTagValue(tag *ast.BasicLit, key string) (name string, flags []string, ok bool) {
	raw := strings.Trim(tag.Value, "`")
	value, ok := lookupTag(raw, key)
	if !ok {
		return value, nil, ok
	}
	values := strings.Split(value, ",")
	return values[0], values[1:], true
}

func lookupTag(tag, key string) (string, bool) {
	for tag != "" {
		i := 0
		for i < len(tag) && tag[i] == ' ' {
			i++
		}
		tag = tag[i:]
		if tag == "" {
			break
		}
		i = 0
		for i < len(tag) && tag[i] > ' ' && tag[i] != ':' && tag[i] != '"' && tag[i] != 0x7f {
			i++
		}
		if i == 0 || i+1 >= len(tag) || tag[i] != ':' || tag[i+1] != '"' {
			break
		}
		name := tag[:i]
		tag = tag[i+1:]
		i = 1
		for i < len(tag) && tag[i] != '"' {
			if tag[i] == '\\' {
				i++
			}
			i++
		}
		if i >= len(tag) {
			break
		}
		qvalue := tag[:i+1]
		tag = tag[i+1:]
		if key == name {
			value, err := strconv.Unquote(qvalue)
			if err != nil {
				break
			}
			return value, true
		}
	}
	return "", false
}
