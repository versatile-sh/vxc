package config

import (
	"path"
	"regexp"
	"strings"

	"go.yaml.in/yaml/v3"
)

// Glob is a slash-separated pattern: * and ? and [...] as in path.Match inside one folder, ** for any number of
// folders. A pattern with no slash matches the base name at any depth.
type Glob string

// UnmarshalYAML reads a pattern and fails with its line when path.Match rejects it.
func (g *Glob) UnmarshalYAML(n *yaml.Node) error {
	if _, err := path.Match(n.Value, ""); err != nil || n.Kind != yaml.ScalarNode {
		return problem(n, "invalid glob %q", n.Value)
	}
	*g = Glob(n.Value)
	return nil
}

func (g Glob) match(rel string) bool {
	p := string(g)
	if !strings.Contains(p, "/") {
		p = "**/" + p
	}
	return segments(strings.Split(p, "/"), strings.Split(rel, "/"))
}

func segments(pat, name []string) bool {
	switch {
	case len(pat) == 0:
		return len(name) == 0
	case pat[0] == "**":
		for i := 0; i <= len(name); i++ {
			if segments(pat[1:], name[i:]) {
				return true
			}
		}
		return false
	case len(name) == 0:
		return false
	}
	ok, _ := path.Match(pat[0], name[0])
	return ok && segments(pat[1:], name[1:])
}

func anyMatch(globs []Glob, rel string) bool {
	for _, g := range globs {
		if g.match(rel) {
			return true
		}
	}
	return false
}

// Regexp is a regular expression matched anywhere in a slash path, as golangci-lint matches exclusions.paths.
type Regexp struct{ *regexp.Regexp }

// UnmarshalYAML reads an expression and fails with its line when it does not compile.
func (r *Regexp) UnmarshalYAML(n *yaml.Node) error {
	re, err := regexp.Compile(n.Value)
	if err != nil || n.Kind != yaml.ScalarNode {
		return problem(n, "invalid regular expression %q", n.Value)
	}
	r.Regexp = re
	return nil
}
