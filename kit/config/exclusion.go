package config

import (
	"slices"
	"strings"
)

// Exclusion drops the findings that match every field it sets, as a golangci-lint exclusion rule does; an empty field
// matches everything. docs/configuration.md describes each field.
type Exclusion struct {
	Linters    []string `yaml:"linters"`
	Path       *Regexp  `yaml:"path"`
	PathExcept *Regexp  `yaml:"path-except"`
	Text       *Regexp  `yaml:"text"`
	Source     *Regexp  `yaml:"source"`
}

// Matches reports whether the finding of linter at the file rel, with message text, is dropped; line returns the source
// line of the finding and is called only when Source is set.
func (e Exclusion) Matches(linter, rel, text string, line func() string) bool {
	if len(e.Linters) > 0 && !slices.Contains(e.Linters, linter) {
		return false
	}
	if e.Path != nil && !e.Path.MatchString(rel) || e.PathExcept != nil && e.PathExcept.MatchString(rel) {
		return false
	}
	if e.Text != nil && !e.Text.MatchString(text) {
		return false
	}
	return e.Source == nil || e.Source.MatchString(line())
}

// Watcher sees every finding Excluding judges, before an exclusion applies; read-through uses it for warn-unused.
type Watcher interface {
	Saw(linter, rel, text string, line func() string)
}

// Excluding reports whether a finding is dropped by one of the exclusions (see Exclusion.Matches), after Watcher saw it.
func (c *Config[O]) Excluding(linter, rel, text string, line func() string) bool {
	if c == nil {
		return false
	}
	if c.Watcher != nil {
		c.Watcher.Saw(linter, rel, text, line)
	}
	return slices.ContainsFunc(c.Exclusions, func(e Exclusion) bool { return e.Matches(linter, rel, text, line) })
}

// WantsSource reports whether an exclusion reads the source line of a finding.
func (c *Config[O]) WantsSource() bool {
	return c != nil && slices.ContainsFunc(c.Exclusions, func(e Exclusion) bool { return e.Source != nil }) || slices.ContainsFunc(c.Severities, func(s Severity) bool { return s.Source != nil })
}

// ExclusionsKey is a string that changes whenever an exclusion does, for cache keys.
func (c *Config[O]) ExclusionsKey() string {
	if c == nil {
		return ""
	}
	var b strings.Builder
	for _, e := range c.Exclusions {
		b.WriteString(strings.Join(e.Linters, ","))
		for _, r := range []*Regexp{e.Path, e.PathExcept, e.Text, e.Source} {
			b.WriteByte(0)
			if r != nil {
				b.WriteString(r.String())
			}
		}
		b.WriteByte('\n')
	}
	c.severitiesKey(&b)
	return b.String()
}
