package app

import (
	"bytes"
	"errors"
	"fmt"
	"go/token"
	"slices"

	"github.com/versatile-sh/go-versatile/config"
	"github.com/versatile-sh/go-versatile/nolint"
	"github.com/versatile-sh/go-versatile/port"
	"github.com/versatile-sh/go-versatile/service"
)

func configPath(path string, none bool, root, modRoot string) (string, error) {
	switch {
	case none && path != "":
		return "", errors.New("-config and -no-config cannot be used together")
	case none:
		return "", nil
	case path != "":
		return path, nil
	}
	found, _ := config.Find(root, modRoot)
	return found, nil
}

func loadConfig(path string, none bool, root, modRoot string) (cfg *config.Config, err error) {
	file, err := configPath(path, none, root, modRoot)
	if err == nil && file != "" {
		cfg, err = config.Load(file)
	}
	return cfg, err
}

func selectRules(spec string, cfg *config.Config) ([]port.SyntaxRule, *config.Config, error) {
	all, err := config.Build(optionsOf(cfg))
	if err != nil {
		return nil, nil, err
	}
	names := splitList(spec)
	for _, n := range names {
		if !slices.ContainsFunc(all, func(r port.SyntaxRule) bool { return r.Name() == n }) {
			return nil, nil, fmt.Errorf("unknown rule %q; known rules: %s", n, ruleNames(all))
		}
	}
	if len(names) > 0 {
		cfg = cfg.Force(names)
	}
	return slices.DeleteFunc(all, func(r port.SyntaxRule) bool {
		if len(names) > 0 {
			return !slices.Contains(names, r.Name())
		}
		return !cfg.Enabled(r.Name())
	}), cfg, nil
}

func optionsOf(cfg *config.Config) config.Options {
	if cfg == nil {
		return config.Options{}
	}
	return cfg.Options
}

func dropExcluded(files []string, cfg *config.Config) []string {
	if cfg == nil || len(cfg.Exclude) == 0 {
		return files
	}
	return slices.DeleteFunc(files, func(f string) bool { return cfg.Excluded(cfg.Rel(f)) })
}

func countErrors(found []port.Finding) int {
	n := 0
	for _, f := range found {
		if f.Severity == port.Error {
			n++
		}
	}
	return n
}

var nolintMark = []byte("nolint")

func mentionsNolint(src []byte) bool { return bytes.Contains(src, nolintMark) }

func levelled(cfg *config.Config, rel string, in []port.Finding) []port.Finding {
	if cfg == nil {
		return in
	}
	out := in[:0]
	for _, k := range in {
		switch cfg.Level(k.Rule, rel) {
		case config.Warn:
			k.Severity = port.Warn
			out = append(out, k)
		case config.Error:
			out = append(out, k)
		}
	}
	return out
}

func newFilter(cfg *config.Config, rules []port.SyntaxRule) service.Filter {
	running := make([]string, len(rules))
	for i, r := range rules {
		running[i] = r.Name()
	}
	return func(f port.File, fset *token.FileSet, found []port.Finding) []port.Finding {
		rel := cfg.Rel(f.Path)
		found = levelled(cfg, rel, found)
		if f.Src != nil && !mentionsNolint(f.Src) {
			return found
		}
		idx := nolint.Parse(fset, f.AST)
		found = idx.Suppress(found)
		if cfg.Level(nolint.Unused, rel) == config.Off {
			return found
		}
		active := func(rule string) bool { return slices.Contains(running, rule) && cfg.Level(rule, rel) != config.Off }
		return append(found, levelled(cfg, rel, idx.Unused(active))...)
	}
}
