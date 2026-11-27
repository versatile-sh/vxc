package host

import (
	gomodguard "github.com/ryancurrah/gomodguard"
	gomodguardv2 "github.com/ryancurrah/gomodguard/v2"
	"github.com/versatile-sh/vxc/lint/typedapi"
	"golang.org/x/mod/modfile"
	"golang.org/x/tools/go/analysis"
)

func gomodguardV2Linter(s typedapi.GomodguardV2Settings) (*analysis.Analyzer, error) {
	cfg := &gomodguardv2.Configuration{LocalReplaceDirectives: s.LocalReplaceDirectives}
	for _, r := range s.Allowed {
		m := gomodguardv2.AllowedModule{Module: r.Module, MatchType: gomodguardv2.MatchType(r.MatchType)}
		if err := constraint(r.Version, &m.Version); err != nil {
			return nil, err
		}
		cfg.Allowed = append(cfg.Allowed, m)
	}
	for _, r := range s.Blocked {
		m := gomodguardv2.BlockedModule{Module: r.Module, MatchType: gomodguardv2.MatchType(r.MatchType), Recommendations: r.Recommendations, Reason: r.Reason}
		if err := constraint(r.Version, &m.Version); err != nil {
			return nil, err
		}
		cfg.Blocked = append(cfg.Blocked, m)
	}
	idle := len(cfg.Allowed)+len(cfg.Blocked) == 0 && !cfg.LocalReplaceDirectives
	if cfg.InitMatchers() != nil {
		idle = true
	}
	return guardAnalyzer("gomodguard_v2", idle, func(f *modfile.File) func(string) []gomodguard.Issue {
		p := &gomodguardv2.Processor{Config: cfg, Modfile: f}
		p.SetBlockedModules()
		return func(name string) []gomodguard.Issue {
			var out []gomodguard.Issue
			for _, i := range p.ProcessFiles([]string{name}) {
				out = append(out, gomodguard.Issue(i))
			}
			return out
		}
	}), nil
}
