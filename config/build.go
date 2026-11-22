package config

import (
	"errors"

	"github.com/versatile-sh/go-versatile/core/adrref"
	"github.com/versatile-sh/go-versatile/core/clockseam"
	"github.com/versatile-sh/go-versatile/core/denyimport"
	"github.com/versatile-sh/go-versatile/core/doccomment"
	"github.com/versatile-sh/go-versatile/core/envroot"
	"github.com/versatile-sh/go-versatile/core/forbidcall"
	"github.com/versatile-sh/go-versatile/core/layout"
	"github.com/versatile-sh/go-versatile/core/noinit"
	"github.com/versatile-sh/go-versatile/port"
)

// Options holds the per-rule options of the file, one field per configurable rule.
type Options struct {
	ClockSeam  clockseam.Options  `yaml:"clock-seam"`
	EnvRoot    envroot.Options    `yaml:"env-root"`
	Layout     layout.Options     `yaml:"layout"`
	ForbidCall forbidcall.Options `yaml:"forbid-call"`
	DenyImport denyimport.Options `yaml:"deny-import"`
}

// OptionError is an options block that its rule rejected.
type OptionError struct {
	Rule string
	Err  error
}

// Error returns the options path and the rule's message.
func (e *OptionError) Error() string { return "options." + e.Rule + ": " + e.Err.Error() }

// Unwrap returns the rule's error.
func (e *OptionError) Unwrap() error { return e.Err }

// Build returns every syntax rule in its fixed order, configured with the options; the zero Options give the shared defaults.
func Build(o Options) ([]port.SyntaxRule, error) {
	forbid, err1 := forbidcall.Rule{}.Configure(o.ForbidCall)
	deny, err2 := denyimport.Rule{}.Configure(o.DenyImport)
	rules := []port.SyntaxRule{doccomment.Rule{}, adrref.Rule{}, clockseam.Rule{}.Configure(o.ClockSeam), envroot.Rule{}.Configure(o.EnvRoot),
		layout.Rule{}.Configure(o.Layout), noinit.Rule{}, forbid, deny}
	var errs []error
	for _, e := range []*OptionError{{forbidcall.Name, err1}, {denyimport.Name, err2}} {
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
