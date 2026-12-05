package migrate

import (
	"regexp"

	"github.com/gobwas/glob"

	"github.com/versatile-sh/vxc/lint/typedapi"
)

func wrapcheckReadable(s map[string]any) bool {
	cfg, err := typedapi.DecodeSettings[typedapi.WrapcheckSettings]("wrapcheck", s)
	if err != nil {
		return false
	}
	for _, re := range append([]string(cfg.IgnoreSigRegexps), cfg.IgnoreInterfaceRegexps...) {
		if _, err := regexp.Compile(re); err != nil {
			return false
		}
	}
	for _, g := range cfg.IgnorePackageGlobs {
		if _, err := glob.Compile(g); err != nil {
			return false
		}
	}
	return true
}
