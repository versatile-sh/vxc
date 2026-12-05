package format

import (
	gciconfig "github.com/daixiang0/gci/pkg/config"
	"github.com/daixiang0/gci/pkg/parse"
	"github.com/daixiang0/gci/pkg/section"
	"github.com/daixiang0/gci/pkg/specificity"
)

type stdSection struct{ std map[string]bool }

func (s stdSection) MatchSpecificity(spec *parse.GciImports) specificity.MatchSpecificity {
	if s.std[spec.Path] {
		return specificity.StandardMatch{}
	}
	return specificity.MisMatch{}
}

func (stdSection) String() string { return section.StandardType }

func (stdSection) Type() string { return section.StandardType }

// StandardSection makes gci's standard section of cfg match std, the toolchain's standard packages or golangci-lint's
// table, instead of gci's built-in list, which lacks packages added after it was generated (fmt/DIVERGENCES.md).
func StandardSection(cfg *gciconfig.Config, std map[string]bool) {
	for i, s := range cfg.Sections {
		if s.Type() == section.StandardType {
			cfg.Sections[i] = stdSection{std}
		}
	}
}
