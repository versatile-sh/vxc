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
	if strings.IndexByte(p, '/') < 0 {
		return anyDepth(p, true, rel, true)
	}
	return segments(p, true, rel, true)
}

func cut(s string) (head, rest string, more bool) {
	if i := strings.IndexByte(s, '/'); i >= 0 {
		return s[:i], s[i+1:], true
	}
	return s, "", false
}

func anyDepth(pat string, patOK bool, name string, nameOK bool) bool {
	for {
		if segments(pat, patOK, name, nameOK) {
			return true
		}
		if !nameOK {
			return false
		}
		_, name, nameOK = cut(name)
	}
}

func segments(pat string, patOK bool, name string, nameOK bool) bool {
	if !patOK {
		return !nameOK
	}
	head, rest, restOK := cut(pat)
	if head == "**" {
		return anyDepth(rest, restOK, name, nameOK)
	}
	if !nameOK {
		return false
	}
	seg, tail, tailOK := cut(name)
	ok, _ := path.Match(head, seg)
	return ok && segments(rest, restOK, tail, tailOK)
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
