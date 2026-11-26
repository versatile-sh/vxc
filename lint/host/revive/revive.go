// Package revive hosts revive under golangci-lint's revive name, settings and wording.
package revive

import (
	"errors"
	"fmt"
	"go/ast"
	"math"
	"reflect"
	"strconv"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/host/internal/shared"
	goversion "github.com/versatile-sh/vxc/lint/host/revive/internal/goversion"
	"github.com/versatile-sh/vxc/lint/host/revive/internal/revive/config"
	"github.com/versatile-sh/vxc/lint/host/revive/internal/revive/lint"
	"github.com/versatile-sh/vxc/lint/typedapi"
)

type reviveRun struct {
	config lint.Config
	rules  []lint.Rule
	max    int
}

// Linter builds the hosted revive from its golangci-lint settings.
func Linter(s typedapi.ReviveSettings) (*analysis.Analyzer, error) {
	r, err := reviveSetup(s)
	if err != nil {
		return nil, err
	}
	return &analysis.Analyzer{
		Name:       "revive",
		Doc:        "runs revive's rules, with golangci-lint's revive settings and wording",
		ResultType: reflect.TypeFor[struct{}](),
		Run:        r.run,
	}, nil
}

var needsTypes = map[string]bool{
	"atomic": true, "context-keys-type": true, "epoch-naming": true, "string-of-int": true, "time-equal": true,
	"time-naming": true, "unexported-return": true, "unhandled-error": true,
}

func importsStdlib(files []*ast.File) bool {
	for _, f := range files {
		for _, im := range f.Imports {
			path, err := strconv.Unquote(im.Path.Value)
			if err != nil || path == "C" {
				continue
			}
			if first, _, _ := strings.Cut(path, "/"); !strings.Contains(first, ".") {
				return true
			}
		}
	}
	return false
}

func reviveSetup(s typedapi.ReviveSettings) (*reviveRun, error) {
	if s.Confidence != nil && *s.Confidence == 0 {
		s.Confidence = nil
	}
	if s.EnableAllRules && s.EnableDefaultRules {
		return nil, errors.New("enable-all-rules and enable-default-rules cannot be combined")
	}
	c := lint.Config{
		Confidence: config.DefaultConfidence,
		Severity:   lint.Severity(s.Severity),
		Rules:      lint.RulesConfig{},
		Directives: lint.DirectivesConfig{},
	}
	if s.Confidence != nil {
		c.Confidence = *s.Confidence
	}
	if c.Severity == "" {
		c.Severity = lint.SeverityWarning
	}
	for _, d := range s.Directives {
		c.Directives[d.Name] = lint.DirectiveConfig{Severity: lint.Severity(d.Severity)}
	}
	for _, r := range s.Rules {
		if r.Name == "" {
			return nil, errors.New("a rule needs a name")
		}
		args, ok := reviveArgs(r.Arguments).([]any)
		if !ok {
			args = nil
		}
		c.Rules[r.Name] = lint.RuleConfig{Arguments: args, Severity: lint.Severity(r.Severity), Disabled: r.Disabled, Exclude: r.Exclude}
	}
	switch {
	case s.EnableAllRules:
		c.EnableAllRules = true
	case s.EnableDefaultRules || reflect.ValueOf(s).IsZero():
		c.EnableDefaultRules = true
	}
	config.Normalize(&c)
	for k, rc := range c.Rules {
		if err := rc.Initialize(); err != nil {
			return nil, fmt.Errorf("rule %s: %w", k, err)
		}
		c.Rules[k] = rc
	}
	rules, err := reviveRules(c)
	if err != nil {
		return nil, err
	}
	return &reviveRun{config: c, rules: rules, max: s.MaxOpenFiles}, nil
}

func reviveRules(c lint.Config) ([]lint.Rule, error) {
	known := map[string]lint.Rule{}
	for _, r := range config.AllRules() {
		known[r.Name()] = r
	}
	var out []lint.Rule
	for name, rc := range c.Rules {
		proto, ok := known[name]
		if !ok && name == "imports-blacklist" {
			proto, ok = known["imports-blocklist"]
		}
		if !ok {
			return nil, fmt.Errorf("cannot find rule: %s", name)
		}
		if rc.Disabled {
			continue
		}
		r := reflect.New(reflect.TypeOf(proto).Elem()).Interface().(lint.Rule)
		if cr, ok := r.(lint.ConfigurableRule); ok {
			if err := cr.Configure(rc.Arguments); err != nil {
				return nil, fmt.Errorf("cannot configure rule: %q: %w", name, err)
			}
		}
		out = append(out, r)
	}
	return out, nil
}

func reviveArgs(v any) any {
	switch x := v.(type) {
	case float64:
		if x == math.Trunc(x) && math.Abs(x) < 1<<53 {
			return int64(x)
		}
		return x
	case []any:
		out := make([]any, len(x))
		for i, e := range x {
			out[i] = reviveArgs(e)
		}
		return out
	case map[string]any:
		out := make(map[string]any, len(x))
		for k, e := range x {
			out[k] = reviveArgs(e)
		}
		return out
	}
	return v
}

func (r *reviveRun) run(pass *analysis.Pass) (any, error) {
	files := shared.Sources(pass)
	var names []string
	for name := range files {
		if strings.HasSuffix(name, ".go") {
			names = append(names, name)
		}
	}
	if len(names) == 0 {
		return struct{}{}, nil
	}
	c := r.config
	if v := pass.Pkg.GoVersion(); v != "" {
		if gv, err := goversion.NewVersion(strings.TrimPrefix(v, "go")); err == nil {
			c.GoVersion = gv
		}
	}
	if c.GoVersion == nil && pass.Module != nil && pass.Module.GoVersion != "" {
		if gv, err := goversion.NewVersion(pass.Module.GoVersion); err == nil {
			c.GoVersion = gv
		}
	}
	if c.GoVersion == nil {
		c.GoVersion = goversion.Must(goversion.NewVersion("1.0"))
	}
	l := lint.New(func(p string) ([]byte, error) { return pass.ReadFile(p) }, r.max)
	failures, err := l.Lint([][]string{names}, r.rules, c)
	if err != nil {
		return nil, err
	}
	var internal error
	typed := pass.TypesInfo != nil && pass.Pkg != nil
	noTypes := !typed && importsStdlib(pass.Files)
	for f := range failures {
		if f.IsInternal() {
			internal = errors.New(f.Failure)
			continue
		}
		if noTypes && needsTypes[f.RuleName] {
			continue
		}
		src, ok := files[f.Position.Start.Filename]
		if !ok {
			continue
		}
		pos := src.Pos(f.Position.Start.Line, f.Position.Start.Column)
		if !pos.IsValid() {
			continue
		}
		d := analysis.Diagnostic{Pos: pos, Message: f.RuleName + ": " + f.Failure}
		if f.Position.Start.Column == 0 {
			d.Category = typedapi.LineOnly
		}
		pass.Report(d)
	}
	if internal != nil {
		return nil, internal
	}
	return struct{}{}, nil
}
