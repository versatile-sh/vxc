package host

import (
	"github.com/godoc-lint/godoc-lint/pkg/compose"
	"github.com/godoc-lint/godoc-lint/pkg/config"
	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/typedapi"
)

func godoclintLinter(s typedapi.GodoclintSettings) (*analysis.Analyzer, error) {
	if err := s.Check(); err != nil {
		return nil, err
	}
	yes := true
	pc := &config.PlainConfig{
		Enable:  s.Enable,
		Disable: s.Disable,
		Options: &config.PlainRuleOptions{
			SinglePkgDocIncludeTests:         &yes,
			MaxLenIncludeTests:               &yes,
			RequireDocIncludeTests:           &yes,
			RequireStdlibDoclinkIncludeTests: &yes,
			NoUnusedLinkIncludeTests:         &yes,
			MaxLenLength:                     s.Options.MaxLen.Length,
			MaxLenIgnorePatterns:             []string{`^\+kubebuilder:`},
			RequireDocIgnoreExported:         s.Options.RequireDoc.IgnoreExported,
			RequireDocIgnoreUnexported:       s.Options.RequireDoc.IgnoreUnexported,
			StartWithNameIncludeUnexported:   s.Options.StartWithName.IncludeUnexported,
		},
	}
	if s.Default != "" {
		pc.Default = &s.Default
	}
	c := compose.Compose(compose.CompositionConfig{BaseDir: "/", BaseDirPlainConfig: pc})
	return c.Analyzer.GetAnalyzer(), nil
}
