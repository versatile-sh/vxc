package typed

import (
	"github.com/versatile-sh/vxc/tools/staticcheck/config"

	"github.com/versatile-sh/vxc/lint/host"
)

// StaticcheckFor returns the staticcheck config a run of settings reads instead of staticcheck.conf files, or nil when
// settings has no staticcheck key, so the run keeps reading them. Pass it as Options.Staticcheck of that run.
func StaticcheckFor(settings map[string]map[string]any) (*config.Config, error) {
	m, ok := settings["staticcheck"]
	if !ok {
		return nil, nil
	}
	_, cfg, err := host.StaticcheckConfig(m)
	return cfg, err
}
