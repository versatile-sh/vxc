package wrapcheck

import (
	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/typedapi"
)

// Analyzer reports what the hosted wrapcheck reports with golangci-lint's default settings.
var Analyzer = NewAnalyzer(NewDefaultConfig())

// Configure builds the analyzer from the linters.settings.wrapcheck entry.
func Configure(m map[string]any) (*analysis.Analyzer, error) {
	s, err := typedapi.DecodeSettings[typedapi.WrapcheckSettings]("wrapcheck", m)
	if err != nil {
		return nil, err
	}
	return NewAnalyzer(configOf(s)), nil
}

func configOf(s typedapi.WrapcheckSettings) WrapcheckConfig {
	cfg := NewDefaultConfig()
	if len(s.IgnoreSigs) > 0 {
		cfg.IgnoreSigs = s.IgnoreSigs
	}
	cfg.ExtraIgnoreSigs = s.ExtraIgnoreSigs
	cfg.IgnoreSigRegexps = s.IgnoreSigRegexps
	cfg.IgnorePackageGlobs = s.IgnorePackageGlobs
	cfg.IgnoreInterfaceRegexps = s.IgnoreInterfaceRegexps
	cfg.ReportInternalErrors = bool(s.ReportInternalErrors)
	return cfg
}
