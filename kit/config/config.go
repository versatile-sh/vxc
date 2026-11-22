// Package config reads a tool configuration file, validates it strictly with line numbers, and decides the level of a rule for a file.
package config

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/versatile-sh/vxc/kit/nolint"
)

// Override sets rule levels for the files its globs match; the last matching override wins.
type Override struct {
	Files []Glob `yaml:"files"`
	Rules Levels `yaml:"rules"`
}

// Schema is a tool's rule ids and the check of its options block, which joins the *OptionError of each rejected rule.
type Schema[O any] struct {
	Rules []string
	Check func(O) error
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

// Config is a parsed configuration file. A nil *Config means no file: every rule on at error, nolint-unused off, nothing excluded.
type Config[O any] struct {
	Rules     Levels     `yaml:"rules"`
	Options   O          `yaml:"options"`
	Overrides []Override `yaml:"overrides"`
	Exclude   []Glob     `yaml:"exclude"`
	FullParse bool       `yaml:"full-parse"`
	Dir       string     `yaml:"-"`
}

var typeParams = regexp.MustCompile(`(Config)\[[^\]]*\]`)

var lineMessage = regexp.MustCompile(`^(?:yaml: )?(?:unmarshal errors:\n\s*)?line (\d+): (.*)$`)

type finding struct {
	line int
	msg  string
}

// Find returns the nearest file called one of names, tried in that order in each folder, from start up to and including stop,
// or false when there is none.
func Find(start, stop string, names ...string) (string, bool) {
	dir, err := filepath.Abs(start)
	if err != nil {
		return "", false
	}
	stop, _ = filepath.Abs(stop)
	for {
		for _, name := range names {
			p := filepath.Join(dir, name)
			if _, err := os.Stat(p); err == nil {
				return p, true
			}
		}
		if dir == stop || filepath.Dir(dir) == dir {
			return "", false
		}
		dir = filepath.Dir(dir)
	}
}

// Load reads and validates the file at path.
func Load[O any](path string, schema Schema[O]) (*Config[O], error) {
	data, err := os.ReadFile(filepath.Clean(path))
	if err != nil {
		return nil, err
	}
	return Parse(path, data, schema)
}

// Parse validates data as a configuration file found at path. Every problem is reported as path:line: message, sorted by line.
func Parse[O any](path string, data []byte, schema Schema[O]) (*Config[O], error) {
	c := &Config[O]{}
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	var found []finding
	if err := dec.Decode(c); err != nil && !errors.Is(err, io.EOF) {
		found = fromYAML(err)
	}
	if len(found) == 0 {
		found = c.validate(data, schema)
	}
	if len(found) > 0 {
		slices.SortStableFunc(found, func(a, b finding) int { return a.line - b.line })
		lines := make([]string, len(found))
		for i, f := range found {
			lines[i] = path + ":" + strconv.Itoa(f.line) + ": " + f.msg
		}
		return nil, errors.New(strings.Join(lines, "\n"))
	}
	abs, err := filepath.Abs(filepath.Dir(path))
	c.Dir = abs
	return c, err
}

func fromYAML(err error) []finding {
	var te *yaml.TypeError
	msgs := []string{err.Error()}
	if errors.As(err, &te) {
		msgs = te.Errors
	}
	var out []finding
	for _, m := range msgs {
		m = typeParams.ReplaceAllString(m, "$1")
		if sub := lineMessage.FindStringSubmatch(m); sub != nil {
			n, _ := strconv.Atoi(sub[1])
			out = append(out, finding{n, sub[2]})
		} else {
			out = append(out, finding{1, strings.TrimPrefix(m, "yaml: ")})
		}
	}
	return out
}

func (c *Config[O]) validate(data []byte, schema Schema[O]) []finding {
	var root yaml.Node
	_ = yaml.Unmarshal(data, &root)
	known := append(slices.Clone(schema.Rules), nolint.Unused)
	var out []finding
	check := func(ls Levels) {
		for _, e := range ls {
			if !slices.Contains(known, e.Rule) {
				out = append(out, finding{e.Line, fmt.Sprintf("unknown rule %q; known rules: %s", e.Rule, strings.Join(known, ", "))})
			}
		}
	}
	check(c.Rules)
	for i, o := range c.Overrides {
		check(o.Rules)
		if len(o.Files) == 0 {
			out = append(out, finding{line(&root, "overrides", i), "an override needs a non-empty files list"})
		}
	}
	for _, e := range unwrap(schema.Check(c.Options)) {
		var oe *OptionError
		if errors.As(e, &oe) {
			out = append(out, finding{line(&root, "options", oe.Rule), oe.Error()})
		}
	}
	return out
}

func unwrap(err error) []error {
	if j, ok := err.(interface{ Unwrap() []error }); ok {
		return j.Unwrap()
	}
	if err != nil {
		return []error{err}
	}
	return nil
}

func line(n *yaml.Node, path ...any) int {
	if n.Kind == yaml.DocumentNode && len(n.Content) > 0 {
		n = n.Content[0]
	}
	cur := n
	for _, step := range path {
		switch s := step.(type) {
		case string:
			for i := 0; i+1 < len(cur.Content); i += 2 {
				if cur.Content[i].Value == s {
					n, cur = cur.Content[i], cur.Content[i+1]
					break
				}
			}
		case int:
			if s < len(cur.Content) {
				n, cur = cur.Content[s], cur.Content[s]
			}
		}
	}
	return n.Line
}

// Rel returns file as a slash path relative to the folder that holds the config, the form the globs match.
func (c *Config[O]) Rel(file string) string {
	if c == nil {
		return filepath.ToSlash(file)
	}
	abs, err := filepath.Abs(file)
	if err != nil {
		return filepath.ToSlash(file)
	}
	rel, err := filepath.Rel(c.Dir, abs)
	if err != nil {
		return filepath.ToSlash(file)
	}
	return filepath.ToSlash(rel)
}

// Excluded reports whether rel, a path from Rel, matches an exclude glob.
func (c *Config[O]) Excluded(rel string) bool {
	return c != nil && anyMatch(c.Exclude, rel)
}

// Level returns the level of rule for the file rel: the top-level setting, then each matching override in order.
func (c *Config[O]) Level(rule, rel string) Level {
	lv := defaultLevel(rule)
	if c == nil {
		return lv
	}
	if v, ok := c.Rules.get(rule); ok {
		lv = v
	}
	for _, o := range c.Overrides {
		if v, ok := o.Rules.get(rule); ok && anyMatch(o.Files, rel) {
			lv = v
		}
	}
	return lv
}

// Enabled reports whether rule can run on some file: it is not off at the top level, or an override turns it on.
func (c *Config[O]) Enabled(rule string) bool {
	if c == nil {
		return defaultLevel(rule) != Off
	}
	top, ok := c.Rules.get(rule)
	if !ok {
		top = defaultLevel(rule)
	}
	if top != Off {
		return true
	}
	return slices.ContainsFunc(c.Overrides, func(o Override) bool {
		v, ok := o.Rules.get(rule)
		return ok && v != Off
	})
}

// Force returns a copy in which the named rules are no longer off at the top level, so a -rules selection beats the file.
// Overrides still apply.
func (c *Config[O]) Force(rules []string) *Config[O] {
	if c == nil {
		return nil
	}
	out := *c
	out.Rules = slices.DeleteFunc(slices.Clone(c.Rules), func(e Entry) bool { return e.Level == Off && slices.Contains(rules, e.Rule) })
	return &out
}

func defaultLevel(rule string) Level {
	if rule == nolint.Unused {
		return Off
	}
	return Error
}
