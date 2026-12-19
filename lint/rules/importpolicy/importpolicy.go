// Package importpolicy is depguard, the allow and deny lists on import paths of golangci-lint, as a per-file syntax rule.
// depguard is GPL-3.0: written from its black-box specification (SPEC.md), no shared code (see NOTICE).
package importpolicy

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/versatile-sh/vxc/kit/port"
	"github.com/versatile-sh/vxc/lint/golang/shallow"

	vx "github.com/versatile-sh/vxc/parser/ast"
)

// Name is the rule name used in findings and in rule selection.
const Name = "import-policy"

// MainName is the name of the implicit policy a configuration with no policy gets.
const MainName = "Main"

// Denied is a deny entry: an import path prefix, exact when it ends in "$", or $gostd, and the text that explains the ban.
type Denied struct {
	Pkg  string `yaml:"pkg"`
	Desc string `yaml:"desc"`
}

// Policy is one named policy. ListMode is original (the default), strict or lax; Files default to $all.
type Policy struct {
	ListMode string   `yaml:"list-mode"`
	Files    []string `yaml:"files"`
	Allow    []string `yaml:"allow"`
	Deny     []Denied `yaml:"deny"`
}

// Options configures the rule: no Policies does nothing, an empty map holds the implicit policy Main.
// RelativePathMode is what ${base-path} means (cfg, gomod, wd, gitroot); Dir is ${config-path}, set by the loader; GoRoot is where $gostd reads src, the go on PATH by default.
type Options struct {
	Policies         map[string]Policy `yaml:"policies"`
	RelativePathMode string            `yaml:"relative-path-mode"`
	Dir              string            `yaml:"-"`
	GoRoot           string            `yaml:"-"`
}

type mode uint8

const (
	original mode = iota
	strict
	lax
)

type fileEntry struct {
	negated bool
	pattern string
}

type policy struct {
	name   string
	mode   mode
	files  []fileEntry
	allow  *list
	deny   *list
	lookup *baseLookup
}

// Rule reports an import that a policy refuses for the file, as depguard does.
// A policy has allow and deny lists, a list mode and the files it applies to. Off unless a configuration turns it on.
type Rule struct {
	port.NoBodies
	policies []*policy
	wd       string
}

// Configure returns a copy of the rule with the options applied, or an error naming the policy and the problem.
func (r Rule) Configure(o Options) (Rule, error) {
	r.wd, _ = os.Getwd()
	std := stdPackages(o.GoRoot)
	if o.Policies == nil {
		return r, nil
	}
	if len(o.Policies) == 0 {
		r.policies = []*policy{{name: MainName, allow: newList([]string{gostd}, []string{""}, std), deny: newList(nil, nil, std)}}
		return r, nil
	}
	lookup, err := newBaseLookup(o, r.wd)
	if err != nil {
		return r, err
	}
	names := make([]string, 0, len(o.Policies))
	for n := range o.Policies {
		names = append(names, n)
	}
	slices.Sort(names)
	var blocks []string
	r.policies = r.policies[:0:0]
	for _, n := range names {
		p, problems := compilePolicy(n, o.Policies[n], std, lookup)
		if len(problems) > 0 {
			blocks = append(blocks, n+": "+strings.Join(problems, "\n"))
			continue
		}
		r.policies = append(r.policies, p)
	}
	if len(blocks) > 0 {
		return r, errors.New(strings.Join(blocks, "\n"))
	}
	return r, nil
}

func compilePolicy(name string, in Policy, std func() map[string]struct{}, lookup *baseLookup) (*policy, []string) {
	p := &policy{name: name, lookup: lookup}
	var problems []string
	switch strings.ToLower(in.ListMode) {
	case "", "original":
		p.mode = original
	case "strict":
		p.mode = strict
	case "lax":
		p.mode = lax
	default:
		problems = append(problems, in.ListMode+" is not a known list mode")
	}
	var allowTexts, denyText, denyDesc []string
	var emptyAllow, emptyDeny bool
	for _, a := range in.Allow {
		if a == "" {
			emptyAllow = true
			continue
		}
		allowTexts = append(allowTexts, a)
	}
	for _, d := range in.Deny {
		if d.Pkg == "" {
			emptyDeny = true
			continue
		}
		denyText, denyDesc = append(denyText, d.Pkg), append(denyDesc, strings.TrimSpace(d.Desc))
	}
	if emptyAllow {
		problems = append(problems, "allow contains an empty package")
	}
	if emptyDeny {
		problems = append(problems, "deny contains an empty package")
	}
	if len(allowTexts) == 0 && len(denyText) == 0 {
		problems = append(problems, "must have an Allow and/or Deny package list")
	}
	if len(problems) > 0 {
		return nil, problems
	}
	p.allow = newList(allowTexts, make([]string, len(allowTexts)), std)
	p.deny = newList(denyText, denyDesc, std)
	files := in.Files
	if len(files) == 0 {
		files = []string{"$all"}
	}
	for _, f := range files {
		neg := strings.HasPrefix(f, "!")
		f = strings.TrimPrefix(f, "!")
		if _, err := compile(f); err != nil {
			problems = append(problems, err.Error())
			continue
		}
		p.files = append(p.files, fileEntry{negated: neg, pattern: f})
	}
	return p, problems
}

// Name returns the rule name.
func (Rule) Name() string { return Name }

// SilentOnGenerated reports that Check finds nothing in a generated file.
func (Rule) SilentOnGenerated() bool { return true }

func (p *policy) selects(f port.File, abs string) bool {
	positive, hit := false, false
	for _, e := range p.files {
		m := p.matches(e.pattern, f, abs)
		switch {
		case e.negated && m:
			return false
		case !e.negated:
			positive = true
			hit = hit || m
		}
	}
	return !positive || hit
}

func (p *policy) matches(pattern string, f port.File, abs string) bool {
	switch pattern {
	case "$all":
		return true
	case "$test":
		return f.Test
	case "":
		return false
	}
	if strings.Contains(pattern, "${") {
		pattern = p.lookup.expand(pattern, abs)
	}
	g, err := compile(pattern)
	return err == nil && g.match(abs)
}

func (p *policy) refuses(path string) (bool, string) {
	a, _, aok := p.allow.match(path)
	d, desc, dok := p.deny.match(path)
	var refused bool
	switch p.mode {
	case original:
		refused = dok || p.allow.total > 0 && !aok
	case strict:
		refused = !aok || dok && d >= a
	case lax:
		refused = dok && (!aok || d >= a)
	}
	if !refused || !dok {
		return refused, ""
	}
	return true, desc
}

// Check runs the rule on one file; generated files are skipped. The path is the literal as written with the double
// quotes trimmed, and the position is the start of the import spec.
func (r Rule) Check(f port.File, report port.Report) { r.CheckStore(shallow.FromAST(f), report) }

// CheckStore runs Check on the node store.
func (r Rule) CheckStore(t shallow.Tree, report port.Report) bool {
	if t.Generated() || len(t.Store.Imports) == 0 || len(r.policies) == 0 {
		return true
	}
	abs := r.absPath(t.Path)
	var selected []*policy
	for _, p := range r.policies {
		if p.selects(t.File, abs) {
			selected = append(selected, p)
		}
	}
	if len(selected) == 0 {
		return true
	}
	for _, id := range t.Store.Imports {
		spec := t.Store.ImportSpec(id)
		node := spec.Path()
		if t.Store.Kind[node] != vx.KindBasicLit {
			continue
		}
		tok := t.Store.Tok[node]
		path := strings.Trim(string(t.Text(tok)), `"`)
		pos := t.Tok(tok)
		if spec.Name() != 0 {
			_, pos = t.Ident(spec.Name())
		}
		for _, p := range selected {
			refused, desc := p.refuses(path)
			switch {
			case !refused:
			case desc != "":
				report(pos, "import '%s' is not allowed from list '%s': %s", path, p.name, desc)
			default:
				report(pos, "import '%s' is not allowed from list '%s'", path, p.name)
			}
		}
	}
	return true
}

func (r Rule) absPath(path string) string {
	if filepath.IsAbs(path) {
		return filepath.ToSlash(path)
	}
	return filepath.ToSlash(filepath.Join(r.wd, path))
}
