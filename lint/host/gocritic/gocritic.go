// Package gocritic hosts go-critic under golangci-lint's gocritic name, settings and wording.
package gocritic

import (
	"errors"
	"fmt"
	"go/version"
	"maps"
	"math"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"

	"github.com/go-critic/go-critic/checkers"
	"github.com/go-critic/go-critic/linter"
	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/typedapi"
)

var gocriticOffByDefault = []string{linter.ExperimentalTag, linter.OpinionatedTag, linter.PerformanceTag}

var gocriticParamsMu sync.RWMutex

var gocriticEmbedded = sync.OnceValue(checkers.InitEmbeddedRules)

type gocriticParam struct {
	param *linter.CheckerParam
	value any
}

type gocriticPrepared struct {
	infos  []*linter.CheckerInfo
	params []gocriticParam
}

func gocriticPrepare(s typedapi.GocriticSettings) (*gocriticPrepared, error) {
	infos, err := gocriticSelect(s)
	if err != nil {
		return nil, err
	}
	params, err := gocriticParams(s, infos)
	if err != nil {
		return nil, err
	}
	return &gocriticPrepared{infos: infos, params: params}, nil
}

// Linter builds the hosted gocritic from its golangci-lint settings. Default settings are prepared on first use, so loading the embedded ruleguard checkers costs nothing at start-up.
func Linter(s typedapi.GocriticSettings) (*analysis.Analyzer, error) {
	prepare := sync.OnceValues(func() (*gocriticPrepared, error) { return gocriticPrepare(s) })
	if !reflect.ValueOf(s).IsZero() {
		if _, err := prepare(); err != nil {
			return nil, err
		}
	}
	return &analysis.Analyzer{
		Name:       "gocritic",
		Doc:        "runs go-critic's checkers, with golangci-lint's gocritic settings and wording",
		ResultType: reflect.TypeFor[struct{}](),
		Run: func(pass *analysis.Pass) (any, error) {
			p, err := prepare()
			if err != nil {
				return nil, err
			}
			ctx := linter.NewContext(pass.Fset, pass.TypesSizes)
			if v, err := linter.ParseGoVersion(version.Lang(pass.Pkg.GoVersion())); err == nil {
				ctx.GoVersion = v
			}
			ctx.SetPackageInfo(pass.TypesInfo, pass.Pkg)
			checkers, err := gocriticCheckers(ctx, p.infos, p.params)
			if err != nil {
				return nil, err
			}
			for _, f := range pass.Files {
				ctx.SetFileInfo(filepath.Base(pass.Fset.Position(f.Pos()).Filename), f)
				for _, c := range checkers {
					for _, w := range c.Check(f) {
						pass.Report(analysis.Diagnostic{Pos: w.Pos, Message: c.Info.Name + ": " + w.Text})
					}
				}
			}
			return struct{}{}, nil
		},
	}, nil
}

func gocriticCheckers(ctx *linter.Context, infos []*linter.CheckerInfo, params []gocriticParam) ([]*linter.Checker, error) {
	if len(params) == 0 {
		gocriticParamsMu.RLock()
		defer gocriticParamsMu.RUnlock()
		return gocriticBuild(ctx, infos)
	}
	gocriticParamsMu.Lock()
	defer gocriticParamsMu.Unlock()
	saved := make([]any, len(params))
	for i, p := range params {
		saved[i] = p.param.Value
		p.param.Value = p.value
	}
	defer func() {
		for i, p := range params {
			p.param.Value = saved[i]
		}
	}()
	return gocriticBuild(ctx, infos)
}

func gocriticBuild(ctx *linter.Context, infos []*linter.CheckerInfo) ([]*linter.Checker, error) {
	out := make([]*linter.Checker, 0, len(infos))
	for _, info := range infos {
		c, err := linter.NewChecker(ctx, info)
		if err != nil {
			return nil, fmt.Errorf("gocritic: %s: %w", info.Name, err)
		}
		out = append(out, c)
	}
	return out, nil
}

func gocriticSelect(s typedapi.GocriticSettings) ([]*linter.CheckerInfo, error) {
	if err := gocriticEmbedded(); err != nil {
		return nil, fmt.Errorf("gocritic: %w", err)
	}
	all := linter.GetCheckersInfo()
	byName := map[string]*linter.CheckerInfo{}
	tags := map[string]bool{}
	for _, info := range all {
		byName[info.Name] = info
		for _, t := range info.Tags {
			tags[t] = true
		}
	}
	switch {
	case s.EnableAll && s.DisableAll:
		return nil, errors.New("enable-all and disable-all options must not be combined")
	case s.EnableAll && len(s.EnabledChecks) > 0:
		return nil, errors.New("enable-all and enabled-checks options must not be combined")
	case s.EnableAll && len(s.EnabledTags) > 0:
		return nil, errors.New("enable-all and enabled-tags options must not be combined")
	case s.DisableAll && len(s.DisabledChecks) > 0:
		return nil, errors.New("disable-all and disabled-checks options must not be combined")
	case s.DisableAll && len(s.DisabledTags) > 0:
		return nil, errors.New("disable-all and disabled-tags options must not be combined")
	case s.DisableAll && len(s.EnabledChecks) == 0 && len(s.EnabledTags) == 0:
		return nil, errors.New("all checks were disabled, but no one check was enabled: at least one must be enabled")
	}
	for _, n := range s.EnabledChecks {
		if byName[n] == nil {
			return nil, fmt.Errorf("enabled check %q doesn't exist, see gocritic's documentation", n)
		}
		if slices.Contains(s.DisabledChecks, n) {
			return nil, fmt.Errorf("check %q disabled and enabled at one moment", n)
		}
	}
	for _, n := range s.DisabledChecks {
		if byName[n] == nil {
			return nil, fmt.Errorf("disabled check %q doesn't exist, see gocritic documentation", n)
		}
	}
	for _, t := range s.EnabledTags {
		if !tags[t] {
			return nil, fmt.Errorf("enabled tag %q doesn't exist, see gocritic's documentation", t)
		}
		if slices.Contains(s.DisabledTags, t) {
			return nil, fmt.Errorf("tag %q disabled and enabled at one moment", t)
		}
	}
	for _, t := range s.DisabledTags {
		if !tags[t] {
			return nil, fmt.Errorf("disabled tag %q doesn't exist, see gocritic's documentation", t)
		}
	}
	tagged := func(info *linter.CheckerInfo, ts []string) bool {
		return slices.ContainsFunc(info.Tags, func(t string) bool { return slices.Contains(ts, t) })
	}
	var out []*linter.CheckerInfo
	for _, info := range all {
		on := s.EnableAll || !s.DisableAll && !tagged(info, gocriticOffByDefault)
		on = on || tagged(info, s.EnabledTags) || slices.Contains(s.EnabledChecks, info.Name)
		on = on && !tagged(info, s.DisabledTags) && !slices.Contains(s.DisabledChecks, info.Name)
		if on {
			out = append(out, info)
		}
	}
	if len(out) == 0 {
		return nil, errors.New("eventually all checks were disabled: at least one must be enabled")
	}
	return out, nil
}

func gocriticParams(s typedapi.GocriticSettings, infos []*linter.CheckerInfo) ([]gocriticParam, error) {
	known := map[string]*linter.CheckerInfo{}
	for _, info := range linter.GetCheckersInfo() {
		known[strings.ToLower(info.Name)] = info
	}
	var out []gocriticParam
	for _, checker := range slices.Sorted(maps.Keys(s.Settings)) {
		info := known[strings.ToLower(checker)]
		if info == nil {
			return nil, fmt.Errorf("invalid check settings: check %q doesn't exist, see gocritic documentation", strings.ToLower(checker))
		}
		if !slices.ContainsFunc(infos, func(i *linter.CheckerInfo) bool { return i.Name == info.Name }) {
			continue
		}
		values := s.Settings[checker]
		for _, key := range slices.Sorted(maps.Keys(values)) {
			name := ""
			for pn := range info.Params {
				if strings.EqualFold(pn, key) {
					name = pn
				}
			}
			if name == "" {
				existing := slices.Sorted(maps.Keys(info.Params))
				return nil, fmt.Errorf("checker %s config param %s doesn't exist, all existing: [%s]", info.Name, key, strings.Join(existing, " "))
			}
			p := info.Params[name]
			v, err := gocriticValue(p.Value, values[key])
			if err != nil {
				return nil, fmt.Errorf("checker %s config param %s: %w", info.Name, name, err)
			}
			if info.Name == "ruleguard" && name == "rules" && strings.Contains(v.(string), "${") {
				return nil, fmt.Errorf("checker ruleguard config param rules: the ${base-path} and ${config-path} placeholders are resolved only in a .golangci.yml read directly: %q", v)
			}
			out = append(out, gocriticParam{param: p, value: v})
		}
	}
	return out, nil
}

func gocriticValue(def, v any) (any, error) {
	switch def.(type) {
	case int:
		switch n := v.(type) {
		case int:
			return n, nil
		case float64:
			if n == math.Trunc(n) {
				return int(n), nil
			}
		}
		return nil, fmt.Errorf("want an integer, got %v", v)
	case bool:
		if b, ok := v.(bool); ok {
			return b, nil
		}
		return nil, fmt.Errorf("want a boolean, got %v", v)
	default:
		if str, ok := v.(string); ok {
			return str, nil
		}
		return nil, fmt.Errorf("want a string, got %v", v)
	}
}
