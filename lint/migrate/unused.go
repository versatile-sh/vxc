package migrate

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"

	"github.com/versatile-sh/vxc/kit/config"
	"github.com/versatile-sh/vxc/lint/rules"
)

func (p *plan) exclusionKeys(d *doc, ex map[string]any, source string) {
	if ex["warn-unused"] != nil {
		d.flag(ex, "warn-unused")
		p.add(source, "linters.exclusions.warn-unused", "", Migrated, "vxlint prints golangci-lint's warnings when it reads this file through")
	}
	pe := d.strs(ex, "paths-except")
	for _, re := range pe {
		if _, err := regexp.Compile(re); err != nil {
			d.failf("paths-except", "can't compile regexp %q: %v", re, err)
			return
		}
	}
	if len(pe) > 0 {
		p.drops = append(p.drops, outExclusion{PathExcept: "(?:" + strings.Join(pe, ")|(?:") + ")"})
		p.add(source, "linters.exclusions.paths-except", "", Migrated, "written as an exclusion with path-except")
	}
}

// Watch counts, for linters.exclusions.warn-unused, the findings each exclusion pattern and rule of a golangci-lint
// config matches, in golangci-lint's order: paths, then paths-except, then the rules.
type Watch struct {
	paths, except []*watched
	rules         []*watched
	linters       map[string]string
}

type watched struct {
	re   *regexp.Regexp
	rule config.Exclusion
	name string
	used atomic.Bool
}

// WatchUnused applies linters.exclusions.warn-unused of the golangci-lint v2 config at path, read through as res, to cfg:
// the cache goes off, exclusions.paths drop per finding, and cfg.Watcher becomes a *Watch.
func WatchUnused(cfg *rules.Config, path string, res *Result) error {
	m, err := Read(path)
	if err != nil || cfg == nil || !V2(m) {
		return err
	}
	d := &doc{path: path}
	ex := d.obj(d.obj(m, "linters"), "exclusions")
	if !d.flag(ex, "warn-unused") {
		return d.err
	}
	w := &Watch{linters: res.Output.Linters}
	paths := d.strs(ex, "paths")
	for _, p := range paths {
		if re, err := regexp.Compile(p); err == nil {
			w.paths = append(w.paths, &watched{re: re})
			cfg.Exclusions = append(cfg.Exclusions, config.Exclusion{Path: &config.Regexp{Regexp: re}})
		}
	}
	cfg.ExcludeRE = slices.DeleteFunc(cfg.ExcludeRE, func(r config.Regexp) bool { return slices.Contains(paths, r.String()) })
	for _, p := range d.strs(ex, "paths-except") {
		if re, err := regexp.Compile(p); err == nil {
			w.except = append(w.except, &watched{re: re})
		}
	}
	for _, r := range d.list(ex, "rules") {
		if rm, ok := r.(map[string]any); ok {
			w.addRule(d, rm, res.Delegate)
		}
	}
	cfg.NoCache, cfg.Watcher = true, w
	return d.err
}

func (w *Watch) addRule(d *doc, rm map[string]any, delegated []string) {
	linters := d.strs(rm, "linters")
	if slices.ContainsFunc(linters, func(l string) bool { return slices.Contains(delegated, l) }) {
		return
	}
	rule := config.Exclusion{Linters: linters}
	var parts []string
	for _, f := range []struct {
		key, label string
		to         **config.Regexp
	}{{"text", "Text", &rule.Text}, {"source", "Source", &rule.Source}, {"path", "Path", &rule.Path}, {"path-except", "Path Except", &rule.PathExcept}} {
		s := d.str(rm, f.key)
		if s == "" {
			continue
		}
		re, err := regexp.Compile(s)
		if err != nil {
			return
		}
		*f.to = &config.Regexp{Regexp: re}
		parts = append(parts, fmt.Sprintf("%s: %q", f.label, s))
	}
	if len(linters) > 0 {
		parts = append(parts, fmt.Sprintf("Linters: %q", strings.Join(linters, ", ")))
	}
	name := strings.Join(parts, ", ")
	if !slices.ContainsFunc(w.rules, func(r *watched) bool { return r.name == name }) {
		w.rules = append(w.rules, &watched{rule: rule, name: name})
	}
}

// Saw records a finding of the vxlint rule linter in the file rel, with message text, before any exclusion applies.
func (w *Watch) Saw(linter, rel, text string, line func() string) {
	for _, p := range w.paths {
		if p.re.MatchString(rel) {
			p.used.Store(true)
			return
		}
	}
	kept := len(w.except) == 0
	for _, p := range w.except {
		if p.re.MatchString(rel) {
			p.used.Store(true)
			kept = true
		}
	}
	if !kept {
		return
	}
	if l, ok := w.linters[linter]; ok {
		linter = l
	}
	for _, r := range w.rules {
		if r.rule.Matches(linter, rel, text, line) {
			r.used.Store(true)
			return
		}
	}
}

// Warnings are golangci-lint's warn-unused log lines for the patterns and rules that matched no finding.
func (w *Watch) Warnings() []string {
	var out []string
	for _, p := range slices.Concat(w.paths, w.except) {
		if !p.used.Load() {
			out = append(out, logWarning("runner/exclusion_paths", fmt.Sprintf("The pattern %q match no issues", p.re)))
		}
	}
	for _, r := range w.rules {
		if !r.used.Load() {
			out = append(out, logWarning("runner/exclusion_rules", "Skipped 0 issues by rules: ["+r.name+"]"))
		}
	}
	return out
}

func logWarning(scope, msg string) string {
	return "level=warning msg=" + strconv.Quote("["+scope+"] "+msg)
}
