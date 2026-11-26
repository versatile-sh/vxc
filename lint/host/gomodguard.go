package host

import (
	gomodguard "github.com/ryancurrah/gomodguard"
	"github.com/versatile-sh/vxc/lint/typedapi"
	"golang.org/x/mod/modfile"
	"golang.org/x/tools/go/analysis"
)

func gomodguardLinter(s typedapi.GomodguardSettings) *analysis.Analyzer {
	cfg := &gomodguard.Configuration{
		Allowed: gomodguard.Allowed{Modules: s.Allowed.Modules, Domains: s.Allowed.Domains},
		Blocked: gomodguard.Blocked{LocalReplaceDirectives: s.Blocked.LocalReplaceDirectives},
	}
	for _, m := range s.Blocked.Modules {
		rule := map[string]gomodguard.BlockedModule{}
		for k, v := range m {
			rule[k] = gomodguard.BlockedModule{Recommendations: v.Recommendations, Reason: v.Reason}
		}
		cfg.Blocked.Modules = append(cfg.Blocked.Modules, rule)
	}
	for _, m := range s.Blocked.Versions {
		rule := map[string]gomodguard.BlockedVersion{}
		for k, v := range m {
			rule[k] = gomodguard.BlockedVersion{Version: v.Version, Reason: v.Reason}
		}
		cfg.Blocked.Versions = append(cfg.Blocked.Versions, rule)
	}
	idle := len(cfg.Allowed.Modules)+len(cfg.Allowed.Domains)+len(cfg.Blocked.Modules)+len(cfg.Blocked.Versions) == 0 && !cfg.Blocked.LocalReplaceDirectives
	return guardAnalyzer("gomodguard", idle, func(f *modfile.File) func(string) []gomodguard.Issue {
		p := &gomodguard.Processor{Config: cfg, Modfile: f}
		p.SetBlockedModules()
		return func(name string) []gomodguard.Issue { return p.ProcessFiles([]string{name}) }
	})
}
