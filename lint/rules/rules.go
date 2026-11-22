// Package rules builds every syntax rule of vxlint in its fixed order from the per-rule options of the configuration file.
package rules

import (
	"errors"

	"github.com/versatile-sh/vxc/kit/config"
	"github.com/versatile-sh/vxc/kit/port"
	"github.com/versatile-sh/vxc/lint/rules/adrref"
	"github.com/versatile-sh/vxc/lint/rules/clockseam"
	"github.com/versatile-sh/vxc/lint/rules/denyimport"
	"github.com/versatile-sh/vxc/lint/rules/doccomment"
	"github.com/versatile-sh/vxc/lint/rules/envroot"
	"github.com/versatile-sh/vxc/lint/rules/forbidcall"
	"github.com/versatile-sh/vxc/lint/rules/layout"
	"github.com/versatile-sh/vxc/lint/rules/noinit"
)

// Options holds the per-rule options of the file, one field per configurable rule.
type Options struct {
	ClockSeam  clockseam.Options  `yaml:"clock-seam"`
	EnvRoot    envroot.Options    `yaml:"env-root"`
	Layout     layout.Options     `yaml:"layout"`
	ForbidCall forbidcall.Options `yaml:"forbid-call"`
	DenyImport denyimport.Options `yaml:"deny-import"`
}

// Build returns every syntax rule in its fixed order, configured with the options; the zero Options give the shared defaults.
func Build(o Options) ([]port.SyntaxRule, error) {
	forbid, err1 := forbidcall.Rule{}.Configure(o.ForbidCall)
	deny, err2 := denyimport.Rule{}.Configure(o.DenyImport)
	rules := []port.SyntaxRule{doccomment.Rule{}, adrref.Rule{}, clockseam.Rule{}.Configure(o.ClockSeam), envroot.Rule{}.Configure(o.EnvRoot),
		layout.Rule{}.Configure(o.Layout), noinit.Rule{}, forbid, deny}
	var errs []error
	for _, e := range []*config.OptionError{{Rule: forbidcall.Name, Err: err1}, {Rule: denyimport.Name, Err: err2}} {
		if e.Err != nil {
			errs = append(errs, e)
		}
	}
	return rules, errors.Join(errs...)
}

// Names returns the id of every syntax rule in Build order.
func Names() []string {
	rules, _ := Build(Options{})
	names := make([]string, len(rules))
	for i, r := range rules {
		names[i] = r.Name()
	}
	return names
}

// Schema is the rule ids, categories, presets, settings and the options check that kit/config parses a .vxlint.yml against.
func Schema() config.Schema[Options] {
	return config.Schema[Options]{
		Rules:      Names(),
		Categories: Categories,
		Presets:    Presets,
		Settings:   Settings,
		Check:      func(o Options) error { _, err := Build(o); return err },
	}
}

// Default returns every syntax rule with the default options, in the fixed order.
func Default() []port.SyntaxRule {
	rules, _ := Build(Options{})
	return rules
}
