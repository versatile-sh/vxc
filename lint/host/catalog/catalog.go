// Package catalog lists the checks of the hosted multi-check linters, with the one-line description their upstream gives.
package catalog

import (
	"slices"
	"strings"

	_ "github.com/go-critic/go-critic/checkers"
	"github.com/go-critic/go-critic/linter"

	"github.com/versatile-sh/vxc/lint/host/internal/upstream/securego/gosec/analyzers"
	"github.com/versatile-sh/vxc/lint/host/internal/upstream/securego/gosec/rules"
	"github.com/versatile-sh/vxc/lint/host/revive"
)

// Check is one check of a linter: its id, its upstream description (empty when upstream has none) and its tags.
type Check struct {
	ID          string   `json:"id"`
	Description string   `json:"description,omitempty"`
	Tags        []string `json:"tags,omitempty"`
}

// Gocritic returns every go-critic checker with its summary and tags, sorted by name.
func Gocritic() []Check {
	var out []Check
	for _, info := range linter.GetCheckersInfo() {
		out = append(out, Check{ID: info.Name, Description: info.Summary, Tags: slices.Clone(info.Tags)})
	}
	return sorted(out)
}

// Gosec returns every gosec rule and taint analyzer with its description, sorted by id.
func Gosec() []Check {
	var out []Check
	for id, r := range rules.Generate(false).Rules {
		out = append(out, Check{ID: id, Description: r.Description})
	}
	for _, a := range analyzers.Generate(false).Analyzers {
		out = append(out, Check{ID: a.ID, Description: a.Description})
	}
	return sorted(out)
}

// Revive returns the name of every revive rule, sorted.
func Revive() []Check {
	var out []Check
	for _, name := range revive.RuleNames() {
		out = append(out, Check{ID: name})
	}
	return sorted(out)
}

func sorted(c []Check) []Check {
	slices.SortFunc(c, func(a, b Check) int { return strings.Compare(a.ID, b.ID) })
	return c
}
