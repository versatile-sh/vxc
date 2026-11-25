package config

import "strings"

// Severity sets the level of the findings that match every field it sets, as a golangci-lint severity rule does; the
// first matching rule wins.
type Severity struct {
	Linters    []string `yaml:"linters"`
	Path       *Regexp  `yaml:"path"`
	PathExcept *Regexp  `yaml:"path-except"`
	Text       *Regexp  `yaml:"text"`
	Source     *Regexp  `yaml:"source"`
	Level      Level    `yaml:"level"`
}

func (s Severity) matches(linter, rel, text string, line func() string) bool {
	return Exclusion{Linters: s.Linters, Path: s.Path, PathExcept: s.PathExcept, Text: s.Text, Source: s.Source}.Matches(linter, rel, text, line)
}

// SeverityOf returns the level of the first severity rule that matches the finding; line is called only when a rule sets
// Source.
func (c *Config[O]) SeverityOf(linter, rel, text string, line func() string) (Level, bool) {
	if c != nil {
		for _, s := range c.Severities {
			if s.matches(linter, rel, text, line) {
				return s.Level, true
			}
		}
	}
	return Error, false
}

func (c *Config[O]) severitiesKey(b *strings.Builder) {
	for _, s := range c.Severities {
		b.WriteString("severity:" + strings.Join(s.Linters, ",") + string(rune('0'+s.Level)))
		for _, r := range []*Regexp{s.Path, s.PathExcept, s.Text, s.Source} {
			b.WriteByte(0)
			if r != nil {
				b.WriteString(r.String())
			}
		}
		b.WriteByte('\n')
	}
}
