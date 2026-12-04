// Package config reads a tool configuration file, validates it strictly with line numbers, and decides the level of a rule for a file.
package config

import (
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"

	"go.yaml.in/yaml/v3"

	"github.com/versatile-sh/vxc/kit/nolint"

	"github.com/versatile-sh/vxc/kit/debug"
	"github.com/versatile-sh/vxc/kit/memory"
)

// Categories are the groups a rule can belong to, in the order the documentation lists them.
var Categories = []string{"correctness", "suspicious", "style", "perf", "restriction", "pedantic"}

// Kind is the type of a setting.
type Kind uint8

const (
	// String is a single string.
	String Kind = iota
	// Strings is a list of strings.
	Strings
	// Bool is true or false.
	Bool
	// Int is a whole number.
	Int
)

// Override sets rule levels and rule options for the files its globs match; the last matching override wins.
type Override struct {
	Files   []Glob
	Rules   Levels
	options *yaml.Node
}

// Schema is a tool's rule ids, their categories, the rules off unless a file turns them on, its built-in presets, its
// settings with their kind, and the check of an options block, which joins the *OptionError of each rejected rule.
type Schema[O any] struct {
	Rules      []string
	Categories map[string]string
	Off        []string
	Presets    map[string]string
	Settings   map[string]Kind
	Check      func(O) error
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

// Config is a parsed configuration file with its extends already merged in. A nil *Config means no file: every rule on at
// error, nolint-unused off, nothing excluded; the caller leaves out the schema's Off rules.
type Config[O any] struct {
	Rules        Levels
	Categories   Levels
	Options      O
	Overrides    []Override
	Exclude      []Glob
	ExcludeRE    []Regexp
	Exclusions   []Exclusion
	Severities   []Severity
	FullParse    bool
	Typed        []string
	TypedOpts    map[string]map[string]any
	Engine       Engine
	EngineExe    string
	Settings     map[string]any
	Dir          string
	NoCache      bool
	NoUniq       bool
	MaxSame      int
	MaxPerLinter int
	BuildTags    []string
	Memory       memory.Config
	Watcher      Watcher
	Generated    string
	NewCode      NewCode
	newSet       bool
	wholeSet     bool
	cats         map[string]string
	off          []string
	nodes        []*yaml.Node
	fullSet      bool
	cacheSet     bool
	uniqSet      bool
	maxSameSet   bool
	maxPerSet    bool
	force        []string
}

type layer[O any] struct {
	Extends          []Ref                     `yaml:"extends"`
	Categories       Levels                    `yaml:"categories"`
	Rules            Levels                    `yaml:"rules"`
	Options          O                         `yaml:"options"`
	Overrides        []layerOverride[O]        `yaml:"overrides"`
	Exclude          []Glob                    `yaml:"exclude"`
	ExcludeRE        []Regexp                  `yaml:"exclude-regexp"`
	Exclusions       []Exclusion               `yaml:"exclusions"`
	Severities       []Severity                `yaml:"severities"`
	FullParse        *bool                     `yaml:"full-parse"`
	Typed            []string                  `yaml:"typed"`
	TypedOpts        map[string]map[string]any `yaml:"typed-options"`
	Engine           Engine                    `yaml:"typed-engine"`
	EngineExe        string                    `yaml:"typed-executable"`
	Settings         map[string]any            `yaml:"settings"`
	Cache            *bool                     `yaml:"cache"`
	Uniq             *bool                     `yaml:"uniq-by-line"`
	MaxSame          *int                      `yaml:"max-same-issues"`
	MaxPerLinter     *int                      `yaml:"max-issues-per-linter"`
	BuildTags        []string                  `yaml:"build-tags"`
	Memory           memory.Config             `yaml:"memory"`
	Generated        string                    `yaml:"generated"`
	New              *bool                     `yaml:"new"`
	NewFromRev       *string                   `yaml:"new-from-rev"`
	NewFromMergeBase *string                   `yaml:"new-from-merge-base"`
	NewFromPatch     *string                   `yaml:"new-from-patch"`
	WholeFiles       *bool                     `yaml:"whole-files"`
}

type layerOverride[O any] struct {
	Files   []Glob `yaml:"files"`
	Rules   Levels `yaml:"rules"`
	Options O      `yaml:"options"`
}

// Ref is one entry of extends with the line it was written on.
type Ref struct {
	Path string
	Line int
}

// UnmarshalYAML reads a non-empty string.
func (r *Ref) UnmarshalYAML(n *yaml.Node) error {
	if n.Kind != yaml.ScalarNode || n.Value == "" {
		return problem(n, "extends takes a list of config file paths or preset names")
	}
	*r = Ref{n.Value, n.Line}
	return nil
}

var typeParams = sync.OnceValue(func() *regexp.Regexp { return regexp.MustCompile(`(Config|layer|layerOverride)\[[^\]]*\]`) })

var lineMessage = sync.OnceValue(func() *regexp.Regexp {
	return regexp.MustCompile(`^(?:yaml: )?(?:unmarshal errors:\n\s*)?line (\d+): (.*)$`)
})

type finding struct {
	line int
	msg  string
	raw  bool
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

// Parse validates data as a configuration file found at path and merges its extends, read relative to path. Every problem is
// reported as path:line: message, sorted by line.
func Parse[O any](path string, data []byte, schema Schema[O]) (*Config[O], error) {
	n, err := parseNode(path, data)
	if err != nil {
		return nil, err
	}
	return ParseSection(Section{Path: path, Node: n, Strict: true}, schema)
}

// ParseSection is Parse for a section already read, a whole per-tool file or a tool's section of a suite file.
func ParseSection[O any](s Section, schema Schema[O]) (*Config[O], error) {
	abs, err := filepath.Abs(s.Path)
	if err != nil {
		return nil, err
	}
	c, err := parse(s, schema, []string{abs})
	if err != nil {
		return nil, err
	}
	c.Dir = filepath.Dir(abs)
	c.Memory = c.Memory.Over(s.Memory)
	if err := c.Memory.Validate(); err != nil {
		return nil, fmt.Errorf("%s: %w", s, err)
	}
	debug.RecordConfig(s.Path, c)
	return c, nil
}

func parse[O any](s Section, schema Schema[O], stack []string) (*Config[O], error) {
	l := &layer[O]{}
	root := s.Node
	if root == nil {
		root = &yaml.Node{Kind: yaml.MappingNode}
	}
	var found []finding
	if err := s.Check(reflect.TypeFor[layer[O]]()); err != nil {
		found = append(found, finding{msg: err.Error(), raw: true})
	}
	var parents []*Config[O]
	if len(found) == 0 {
		if err := s.Decode(l); err != nil {
			found = fromYAML(err)
		}
	}
	if len(found) == 0 {
		found = l.validate(root, schema)
	}
	if len(found) == 0 {
		parents, found = extend(s, l.Extends, schema, stack)
	}
	if len(found) > 0 {
		slices.SortStableFunc(found, func(a, b finding) int { return a.line - b.line })
		lines := make([]string, len(found))
		for i, f := range found {
			lines[i] = f.msg
			if !f.raw {
				lines[i] = s.Path + ":" + strconv.Itoa(f.line) + ": " + s.prefix() + f.msg
			}
		}
		return nil, errors.New(strings.Join(lines, "\n"))
	}
	c := &Config[O]{cats: schema.Categories, off: schema.Off}
	for _, p := range parents {
		c.overlay(p)
	}
	own := &Config[O]{Rules: l.Rules, Categories: l.Categories, Exclude: l.Exclude, ExcludeRE: l.ExcludeRE, Exclusions: l.Exclusions, Severities: l.Severities, Settings: l.Settings, Typed: l.Typed, TypedOpts: l.TypedOpts, Engine: l.Engine, Memory: l.Memory, fullSet: l.FullParse != nil}
	if l.EngineExe != "" {
		own.EngineExe = l.EngineExe
		if !filepath.IsAbs(own.EngineExe) {
			if abs, err := filepath.Abs(filepath.Join(filepath.Dir(s.Path), own.EngineExe)); err == nil {
				own.EngineExe = abs
			}
		}
	}
	if l.FullParse != nil {
		own.FullParse = *l.FullParse
	}
	if l.Cache != nil {
		own.NoCache, own.cacheSet = !*l.Cache, true
	}
	if n := value(root, "options"); n != nil {
		own.nodes = []*yaml.Node{n}
	}
	for i, o := range l.Overrides {
		own.Overrides = append(own.Overrides, Override{Files: o.Files, Rules: o.Rules, options: value(root, "overrides", i, "options")})
	}
	if l.Uniq != nil {
		own.NoUniq, own.uniqSet = !*l.Uniq, true
	}
	if l.MaxSame != nil {
		own.MaxSame, own.maxSameSet = *l.MaxSame, true
	}
	if l.MaxPerLinter != nil {
		own.MaxPerLinter, own.maxPerSet = *l.MaxPerLinter, true
	}
	own.BuildTags = l.BuildTags
	l.ownFilters(own)
	c.overlay(own)
	for _, n := range c.nodes {
		if err := n.Decode(&c.Options); err != nil {
			return nil, err
		}
	}
	return c, nil
}

func extend[O any](s Section, refs []Ref, schema Schema[O], stack []string) ([]*Config[O], []finding) {
	path := s.Path
	var out []*Config[O]
	var found []finding
	for _, r := range refs {
		name, text, err := source(path, r, schema)
		if err == nil && slices.Contains(stack, name) {
			var names []string
			for _, n := range append(slices.Clone(stack[slices.Index(stack, name):]), name) {
				names = append(names, display(schema, n))
			}
			err = fmt.Errorf("extends cycle: %s", strings.Join(names, " -> "))
		}
		if err == nil && text == nil {
			text, err = os.ReadFile(filepath.Clean(name))
			if errors.Is(err, fs.ErrNotExist) {
				err = fmt.Errorf("extends %q: file not found", r.Path)
			}
		}
		if err != nil {
			found = append(found, finding{line: r.Line, msg: err.Error()})
			continue
		}
		child := name
		if _, ok := schema.Presets[name]; !ok {
			child = filepath.Join(filepath.Dir(path), r.Path)
		}
		n, err := parseNode(child, text)
		var c *Config[O]
		if err == nil {
			c, err = parse(Section{Path: child, Node: n, Strict: s.Strict, Warn: s.Warn}, schema, append(slices.Clone(stack), name))
		}
		if err != nil {
			found = append(found, finding{line: r.Line, msg: err.Error(), raw: true})
			continue
		}
		out = append(out, c)
	}
	return out, found
}

func display[O any](schema Schema[O], name string) string {
	if _, ok := schema.Presets[name]; ok {
		return name
	}
	return filepath.Base(name)
}

func source[O any](path string, r Ref, schema Schema[O]) (string, []byte, error) {
	if text, ok := schema.Presets[r.Path]; ok {
		return r.Path, []byte(text), nil
	}
	switch {
	case strings.HasPrefix(r.Path, "vxc:"):
		return "", nil, fmt.Errorf("unknown preset %q; known presets: %s", r.Path, strings.Join(slices.Sorted(maps.Keys(schema.Presets)), ", "))
	case filepath.IsAbs(r.Path):
		return "", nil, fmt.Errorf("extends %q: the path must be relative to this file", r.Path)
	}
	abs, err := filepath.Abs(filepath.Join(filepath.Dir(path), r.Path))
	return abs, nil, err
}

func (c *Config[O]) overlay(p *Config[O]) {
	for _, e := range p.Rules {
		c.Rules = c.Rules.set(e)
	}
	for _, e := range p.Categories {
		c.Categories = c.Categories.set(e)
	}
	c.nodes = append(c.nodes, p.nodes...)
	c.Overrides = append(c.Overrides, p.Overrides...)
	c.Memory = p.Memory.Over(c.Memory)
	c.Exclude = append(c.Exclude, p.Exclude...)
	c.ExcludeRE = append(c.ExcludeRE, p.ExcludeRE...)
	c.Exclusions = append(c.Exclusions, p.Exclusions...)
	c.Severities = append(c.Severities, p.Severities...)
	if p.fullSet {
		c.FullParse, c.fullSet = p.FullParse, true
	}
	if p.uniqSet {
		c.NoUniq, c.uniqSet = p.NoUniq, true
	}
	if p.maxSameSet {
		c.MaxSame, c.maxSameSet = p.MaxSame, true
	}
	if p.maxPerSet {
		c.MaxPerLinter, c.maxPerSet = p.MaxPerLinter, true
	}
	if p.BuildTags != nil {
		c.BuildTags = p.BuildTags
	}
	c.overlayFilters(p)
	if p.cacheSet {
		c.NoCache, c.cacheSet = p.NoCache, true
	}
	if p.Typed != nil {
		c.Typed = p.Typed
	}
	for name, o := range p.TypedOpts {
		if c.TypedOpts == nil {
			c.TypedOpts = map[string]map[string]any{}
		}
		c.TypedOpts[name] = o
	}
	if p.Engine != "" {
		c.Engine = p.Engine
	}
	if p.EngineExe != "" {
		c.EngineExe = p.EngineExe
	}
	if len(p.Settings) > 0 {
		if c.Settings == nil {
			c.Settings = map[string]any{}
		}
		maps.Copy(c.Settings, p.Settings)
	}
}

func value(n *yaml.Node, path ...any) *yaml.Node {
	if n.Kind == yaml.DocumentNode && len(n.Content) > 0 {
		n = n.Content[0]
	}
	for _, step := range path {
		var next *yaml.Node
		switch s := step.(type) {
		case string:
			for i := 0; i+1 < len(n.Content); i += 2 {
				if n.Content[i].Value == s {
					next = n.Content[i+1]
				}
			}
		case int:
			if s < len(n.Content) {
				next = n.Content[s]
			}
		}
		if next == nil {
			return nil
		}
		n = next
	}
	return n
}

func fromYAML(err error) []finding {
	var te *yaml.TypeError
	msgs := []string{err.Error()}
	if errors.As(err, &te) {
		msgs = te.Errors
	}
	var out []finding
	for _, m := range msgs {
		m = strings.NewReplacer("config.layerOverride", "config.Override", "config.layer", "config.Config").Replace(typeParams().ReplaceAllString(m, "$1"))
		if sub := lineMessage().FindStringSubmatch(m); sub != nil {
			n, _ := strconv.Atoi(sub[1])
			out = append(out, finding{line: n, msg: sub[2]})
		} else {
			out = append(out, finding{line: 1, msg: strings.TrimPrefix(m, "yaml: ")})
		}
	}
	return out
}

func (l *layer[O]) validate(root *yaml.Node, schema Schema[O]) []finding {
	known := append(slices.Clone(schema.Rules), nolint.Unused)
	var out []finding
	check := func(ls Levels) {
		for _, e := range ls {
			if !slices.Contains(known, e.Rule) {
				out = append(out, finding{line: e.Line, msg: fmt.Sprintf("unknown rule %q; known rules: %s", e.Rule, strings.Join(known, ", "))})
			}
		}
	}
	checkOptions := func(o O, at ...any) {
		for _, e := range unwrap(schema.Check(o)) {
			var oe *OptionError
			if errors.As(e, &oe) {
				out = append(out, finding{line: line(root, append(at, oe.Rule)...), msg: oe.Error()})
			}
		}
	}
	for _, e := range l.Categories {
		if !slices.Contains(Categories, e.Rule) {
			out = append(out, finding{line: e.Line, msg: fmt.Sprintf("unknown category %q; known categories: %s", e.Rule, strings.Join(Categories, ", "))})
		}
	}
	check(l.Rules)
	for i, o := range l.Overrides {
		check(o.Rules)
		if len(o.Files) == 0 {
			out = append(out, finding{line: line(root, "overrides", i), msg: "an override needs a non-empty files list"})
		}
		checkOptions(o.Options, "overrides", i, "options")
	}
	checkOptions(l.Options, "options")
	out = append(out, l.checkFilters(root)...)
	for name, v := range l.Settings {
		kind, ok := schema.Settings[name]
		at := line(root, "settings", name)
		switch {
		case !ok:
			out = append(out, finding{line: at, msg: fmt.Sprintf("unknown setting %q; known settings: %s", name, strings.Join(slices.Sorted(maps.Keys(schema.Settings)), ", "))})
		case !isKind(v, kind):
			out = append(out, finding{line: at, msg: fmt.Sprintf("setting %q must be %s", name, kindNames[kind])})
		}
	}
	return out
}

var kindNames = map[Kind]string{String: "a string", Strings: "a list of strings", Bool: "true or false", Int: "a whole number"}

func isKind(v any, k Kind) bool {
	switch k {
	case String:
		_, ok := v.(string)
		return ok
	case Bool:
		_, ok := v.(bool)
		return ok
	case Int:
		_, ok := v.(int)
		return ok
	}
	list, ok := v.([]any)
	return ok && !slices.ContainsFunc(list, func(e any) bool { _, s := e.(string); return !s })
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
	if d := c.Dir; len(d) > 0 && len(file) > len(d) && file[len(d)] == filepath.Separator && strings.HasPrefix(file, d) && filepath.IsAbs(file) &&
		filepath.Clean(file) == file {
		return filepath.ToSlash(file[len(d)+1:])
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

// Excluded reports whether rel, a path from Rel, matches an exclude glob or an exclude-regexp expression.
func (c *Config[O]) Excluded(rel string) bool {
	return c != nil && (anyMatch(c.Exclude, rel) || slices.ContainsFunc(c.ExcludeRE, func(r Regexp) bool { return r.MatchString(rel) }))
}

// ExcludesTests reports whether exclude holds `**/*_test.go`, which vxlint migrate writes for golangci-lint's run.tests: false, or
// `*_test.go`, the same set of files.
func (c *Config[O]) ExcludesTests() bool {
	return c != nil && slices.ContainsFunc(c.Exclude, func(g Glob) bool { return g == "**/*_test.go" || g == "*_test.go" })
}

// Level returns the level of rule for the file rel: the default, then its category, then the rule's own setting, then each
// matching override in order.
func (c *Config[O]) Level(rule, rel string) Level {
	lv := c.topLevel(rule)
	if c == nil {
		return lv
	}
	for _, o := range c.Overrides {
		if v, ok := o.Rules.get(rule); ok && anyMatch(o.Files, rel) {
			lv = v
		}
	}
	return lv
}

func (c *Config[O]) topLevel(rule string) Level {
	lv := Error
	if rule == nolint.Unused {
		lv = Off
	}
	if c == nil {
		return lv
	}
	if slices.Contains(c.off, rule) {
		lv = Off
	}
	if cat := c.cats[rule]; cat != "" {
		if v, ok := c.Categories.get(cat); ok {
			lv = v
		}
	}
	if v, ok := c.Rules.get(rule); ok {
		lv = v
	}
	if lv == Off && slices.Contains(c.force, rule) {
		lv = Error
	}
	return lv
}

// Enabled reports whether rule can run on some file: it is not off at the top level, or an override turns it on.
func (c *Config[O]) Enabled(rule string) bool {
	if c.topLevel(rule) != Off {
		return true
	}
	return c != nil && slices.ContainsFunc(c.Overrides, func(o Override) bool {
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
	out.force = rules
	return &out
}

// OptionsKey names the set of overrides with options that match the file rel, "" when none does. Files with the same key get the
// same options, and it costs no decoding.
func (c *Config[O]) OptionsKey(rel string) string {
	var key strings.Builder
	if c != nil {
		for i, ov := range c.Overrides {
			if ov.options != nil && anyMatch(ov.Files, rel) {
				key.WriteString(strconv.Itoa(i) + ",")
			}
		}
	}
	return key.String()
}

// Matches reports which overrides apply to the file rel, one bit per override in order; ok is false past 64 overrides.
// Two files with the same bits get the same levels and options.
func (c *Config[O]) Matches(rel string) (bits uint64, ok bool) {
	if c == nil {
		return 0, true
	}
	if len(c.Overrides) > 64 {
		return 0, false
	}
	for i, ov := range c.Overrides {
		if anyMatch(ov.Files, rel) {
			bits |= 1 << i
		}
	}
	return bits, true
}

// OptionsFor returns the options for the file rel: the file's options with the options of each matching override applied in
// order, key by key.
func (c *Config[O]) OptionsFor(rel string) O {
	var zero O
	if c == nil {
		return zero
	}
	o := clone(c.Options)
	for _, ov := range c.Overrides {
		if ov.options != nil && anyMatch(ov.Files, rel) {
			_ = ov.options.Decode(&o)
		}
	}
	return o
}

// OptionRules returns the ids of the rules that some override gives options.
func (c *Config[O]) OptionRules() []string {
	var out []string
	if c == nil {
		return out
	}
	for _, o := range c.Overrides {
		if o.options == nil {
			continue
		}
		for i := 0; i+1 < len(o.options.Content); i += 2 {
			if k := o.options.Content[i].Value; !slices.Contains(out, k) {
				out = append(out, k)
			}
		}
	}
	return out
}

// Setting returns the value of a key of the settings map, or nil when it is not set.
func (c *Config[O]) Setting(name string) any {
	if c == nil {
		return nil
	}
	return c.Settings[name]
}
