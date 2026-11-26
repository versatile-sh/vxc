package revive

import (
	"github.com/versatile-sh/vxc/lint/host/revive/internal/revive/config"
	"github.com/versatile-sh/vxc/lint/typedapi"
)

// SettingsFromFile reads a revive configuration file as revive 1.17.1 reads it with -config: the rules with their arguments,
// severity and exclusions, the directives and the confidence. The top-level exclude key is not read, as revive does not either.
func SettingsFromFile(path string) (typedapi.ReviveSettings, error) {
	c, err := config.GetConfig(path)
	if err != nil {
		return typedapi.ReviveSettings{}, err
	}
	conf := c.Confidence
	s := typedapi.ReviveSettings{
		ErrorCode:          c.ErrorCode,
		WarningCode:        c.WarningCode,
		Severity:           string(c.Severity),
		EnableAllRules:     c.EnableAllRules,
		EnableDefaultRules: c.EnableDefaultRules,
		Confidence:         &conf,
	}
	for name, rc := range c.Rules {
		s.Rules = append(s.Rules, typedapi.ReviveRule{
			Name:      name,
			Severity:  string(rc.Severity),
			Disabled:  rc.Disabled,
			Exclude:   rc.Exclude,
			Arguments: []any(rc.Arguments),
		})
	}
	for name, d := range c.Directives {
		s.Directives = append(s.Directives, typedapi.ReviveDirective{Name: name, Severity: string(d.Severity)})
	}
	return s, nil
}
