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

func isDefaultEnabled(info *linter.CheckerInfo) bool {
	for _, tag := range gocriticOffByDefault {
		if info.HasTag(tag) {
			return false
		}
	}
	return !info.HasTag("security")
}

func hasAnyTag(info *linter.CheckerInfo, tags []string) bool {
	for _, tag := range tags {
		if info.HasTag(tag) {
			return true
		}
	}
	return false
}

func validateGocriticOptions(s typedapi.GocriticSettings, knownChecks map[string]*linter.CheckerInfo, knownLower map[string]*linter.CheckerInfo, knownTags map[string]bool) error {
	switch {
	case s.EnableAll && s.DisableAll:
		return errors.New("enable-all and disable-all options must not be combined")
	case s.EnableAll && len(s.EnabledTags) > 0:
		return errors.New("enable-all and enabled-tags options must not be combined")
	case s.EnableAll && len(s.EnabledChecks) > 0:
		return errors.New("enable-all and enabled-checks options must not be combined")
	case s.DisableAll && len(s.DisabledTags) > 0:
		return errors.New("disable-all and disabled-tags options must not be combined")
	case s.DisableAll && len(s.DisabledChecks) > 0:
		return errors.New("disable-all and disabled-checks options must not be combined")
	case s.DisableAll && len(s.EnabledTags) == 0 && len(s.EnabledChecks) == 0:
		return errors.New("all checks were disabled, but no one check was enabled: at least one must be enabled")
	}

	for _, tag := range s.EnabledTags {
		if !knownTags[tag] {
			return fmt.Errorf("enabled tag %q doesn't exist, see gocritic's documentation", tag)
		}
	}
	for _, tag := range s.DisabledTags {
		if !knownTags[tag] {
			return fmt.Errorf("disabled tag %q doesn't exist, see gocritic's documentation", tag)
		}
	}
	for _, tag := range s.EnabledTags {
		if slices.Contains(s.DisabledTags, tag) {
			return fmt.Errorf("tag %q disabled and enabled at one moment", tag)
		}
	}

	for _, name := range s.EnabledChecks {
		if knownChecks[name] == nil {
			return fmt.Errorf("enabled check %q doesn't exist, see gocritic's documentation", name)
		}
	}
	for _, name := range s.DisabledChecks {
		if knownChecks[name] == nil {
			return fmt.Errorf("disabled check %q doesn't exist, see gocritic documentation", name)
		}
	}
	for _, name := range s.EnabledChecks {
		if slices.Contains(s.DisabledChecks, name) {
			return fmt.Errorf("check %q disabled and enabled at one moment", name)
		}
	}

	for _, name := range slices.Sorted(maps.Keys(s.Settings)) {
		lc := strings.ToLower(name)
		if knownLower[lc] == nil {
			return fmt.Errorf("invalid check settings: check %q doesn't exist, see gocritic documentation", lc)
		}
	}
	return nil
}

func gocriticSelect(s typedapi.GocriticSettings) ([]*linter.CheckerInfo, error) {
	if err := gocriticEmbedded(); err != nil {
		return nil, err
	}
	all := linter.GetCheckersInfo()
	knownChecks := make(map[string]*linter.CheckerInfo, len(all))
	knownLower := make(map[string]*linter.CheckerInfo, len(all))
	knownTags := make(map[string]bool)
	for _, info := range all {
		knownChecks[info.Name] = info
		knownLower[strings.ToLower(info.Name)] = info
		for _, tag := range info.Tags {
			knownTags[tag] = true
		}
	}

	if err := validateGocriticOptions(s, knownChecks, knownLower, knownTags); err != nil {
		return nil, err
	}

	active := make(map[string]bool, len(all))
	switch {
	case s.DisableAll:
	case s.EnableAll:
		for _, info := range all {
			active[info.Name] = true
		}
	default:
		for _, info := range all {
			if isDefaultEnabled(info) {
				active[info.Name] = true
			}
		}
	}

	if len(s.EnabledTags) > 0 {
		for _, info := range all {
			if hasAnyTag(info, s.EnabledTags) {
				active[info.Name] = true
			}
		}
	}
	for _, name := range s.EnabledChecks {
		active[name] = true
	}
	if len(s.DisabledTags) > 0 {
		for _, info := range all {
			if hasAnyTag(info, s.DisabledTags) {
				delete(active, info.Name)
			}
		}
	}
	for _, name := range s.DisabledChecks {
		delete(active, name)
	}

	selected := make([]*linter.CheckerInfo, 0, len(active))
	for _, info := range all {
		if active[info.Name] {
			selected = append(selected, info)
		}
	}
	if len(selected) == 0 {
		return nil, errors.New("eventually all checks were disabled: at least one must be enabled")
	}
	return selected, nil
}

func normalizeParamValue(checkName, paramName string, defaultVal, raw any) (any, error) {
	switch defaultVal.(type) {
	case int:
		switch v := raw.(type) {
		case int:
			return v, nil
		case int8:
			return int(v), nil
		case int16:
			return int(v), nil
		case int32:
			return int(v), nil
		case int64:
			return int(v), nil
		case float64:
			if !math.IsNaN(v) && !math.IsInf(v, 0) && math.Trunc(v) == v && v >= math.MinInt && v <= math.MaxInt {
				return int(v), nil
			}
		}
		return nil, fmt.Errorf("checker %s config param %s: got %T, want an integer", checkName, paramName, raw)
	case bool:
		v, ok := raw.(bool)
		if !ok {
			return nil, fmt.Errorf("checker %s config param %s: got %T, want a boolean", checkName, paramName, raw)
		}
		return v, nil
	case string:
		v, ok := raw.(string)
		if !ok {
			return nil, fmt.Errorf("checker %s config param %s: got %T, want a string", checkName, paramName, raw)
		}
		if checkName == "ruleguard" && paramName == "rules" && strings.Contains(v, "${") {
			return nil, fmt.Errorf("checker %s config param %s: ${base-path} and ${config-path} placeholders are resolved only in a .golangci.yml read directly", checkName, paramName)
		}
		return v, nil
	default:
		return raw, nil
	}
}

func gocriticParams(s typedapi.GocriticSettings, infos []*linter.CheckerInfo) ([]gocriticParam, error) {
	if len(s.Settings) == 0 {
		return nil, nil
	}
	enabledByLower := make(map[string]*linter.CheckerInfo, len(infos))
	for _, info := range infos {
		enabledByLower[strings.ToLower(info.Name)] = info
	}

	gocriticParamsMu.RLock()
	defer gocriticParamsMu.RUnlock()

	var resolved []gocriticParam
	for _, checkKey := range slices.Sorted(maps.Keys(s.Settings)) {
		info := enabledByLower[strings.ToLower(checkKey)]
		if info == nil {
			continue
		}
		paramByLower := make(map[string]string, len(info.Params))
		for k := range info.Params {
			paramByLower[strings.ToLower(k)] = k
		}
		cfgMap := s.Settings[checkKey]
		for _, paramKey := range slices.Sorted(maps.Keys(cfgMap)) {
			canon, ok := paramByLower[strings.ToLower(paramKey)]
			if !ok {
				if len(info.Params) == 0 {
					return nil, fmt.Errorf("checker %s config param %s doesn't exist: checker doesn't have params", info.Name, paramKey)
				}
				existing := slices.Sorted(maps.Keys(info.Params))
				return nil, fmt.Errorf("checker %s config param %s doesn't exist, all existing: %v", info.Name, paramKey, existing)
			}
			cp := info.Params[canon]
			val, err := normalizeParamValue(info.Name, canon, cp.Value, cfgMap[paramKey])
			if err != nil {
				return nil, err
			}
			resolved = append(resolved, gocriticParam{param: cp, value: val})
		}
	}
	return resolved, nil
}
