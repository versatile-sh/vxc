package config

import (
	"fmt"
	"slices"

	"go.yaml.in/yaml/v3"
)

// Level is what a rule does for a file: Error fails the run, Warn only reports, Off does not run.
type Level uint8

const (
	// Error is the default level of an enabled rule.
	Error Level = iota
	// Warn reports findings without failing the run.
	Warn
	// Off disables the rule.
	Off
)

var levelNames = map[string]Level{"error": Error, "warn": Warn, "off": Off}

// UnmarshalYAML reads off, warn or error and fails with the line of any other value.
func (l *Level) UnmarshalYAML(n *yaml.Node) error {
	v, ok := levelNames[n.Value]
	if n.Kind != yaml.ScalarNode || !ok {
		return problem(n, "level must be off, warn or error, got %q", n.Value)
	}
	*l = v
	return nil
}

// Entry is one rule id with its level and the line it was written on.
type Entry struct {
	Rule  string
	Level Level
	Line  int
}

// Levels is a rule id to level mapping in file order.
type Levels []Entry

// UnmarshalYAML reads a mapping of rule id to level and fails on a repeated id.
func (ls *Levels) UnmarshalYAML(n *yaml.Node) error {
	if n.Kind != yaml.MappingNode {
		return problem(n, "expected a mapping of rule id to off, warn or error")
	}
	for i := 0; i+1 < len(n.Content); i += 2 {
		k, v := n.Content[i], n.Content[i+1]
		if _, dup := ls.get(k.Value); dup {
			return problem(k, "rule %q is set twice", k.Value)
		}
		var l Level
		if err := l.UnmarshalYAML(v); err != nil {
			return err
		}
		*ls = append(*ls, Entry{k.Value, l, k.Line})
	}
	return nil
}

func (ls Levels) set(e Entry) Levels {
	for i := range ls {
		if ls[i].Rule == e.Rule {
			ls = slices.Clone(ls)
			ls[i] = e
			return ls
		}
	}
	return append(slices.Clone(ls), e)
}

func (ls Levels) get(rule string) (Level, bool) {
	for _, e := range ls {
		if e.Rule == rule {
			return e.Level, true
		}
	}
	return Error, false
}

func problem(n *yaml.Node, format string, args ...any) error {
	return &yaml.TypeError{Errors: []string{fmt.Sprintf("line %d: %s", n.Line, fmt.Sprintf(format, args...))}}
}
