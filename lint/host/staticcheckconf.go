package host

import (
	"slices"

	"golang.org/x/tools/go/analysis"
	"honnef.co/go/tools/config"

	"github.com/versatile-sh/vxc/lint/typedapi"
)

var staticcheckRun = config.Analyzer.Run

// ResetStaticcheck restores the staticcheck.conf lookup ConfigureStaticcheck replaced.
func ResetStaticcheck() { config.Analyzer.Run = staticcheckRun }

// ConfigureStaticcheck makes the staticcheck checks read their settings from m instead of a staticcheck.conf file, as
// golangci-lint does; a key m omits keeps staticcheck's default. It returns the settings it read.
func ConfigureStaticcheck(m map[string]any) (typedapi.StaticcheckSettings, error) {
	s, err := typedapi.DecodeSettings[typedapi.StaticcheckSettings]("staticcheck", m)
	if err != nil {
		return s, err
	}
	cfg := &config.Config{
		Checks:                  slices.Clone(config.DefaultConfig.Checks),
		Initialisms:             orDefault(s.Initialisms, config.DefaultConfig.Initialisms),
		DotImportWhitelist:      orDefault(s.DotImportWhitelist, config.DefaultConfig.DotImportWhitelist),
		HTTPStatusCodeWhitelist: orDefault(s.HTTPStatusCodeWhitelist, config.DefaultConfig.HTTPStatusCodeWhitelist),
	}
	config.Analyzer.Run = func(*analysis.Pass) (any, error) { return cfg, nil }
	return s, nil
}

func orDefault(v, def []string) []string {
	if v == nil {
		return slices.Clone(def)
	}
	return v
}
