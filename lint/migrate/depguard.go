package migrate

import (
	"fmt"
	"slices"
	"strings"

	"github.com/versatile-sh/vxc/kit/golangcisettings"
	"github.com/versatile-sh/vxc/lint/rules/importpolicy"
)

type outPolicy struct {
	ListMode string       `yaml:"list-mode,omitempty"`
	Files    []string     `yaml:"files,omitempty"`
	Allow    []string     `yaml:"allow,omitempty"`
	Deny     []outPkgDesc `yaml:"deny,omitempty"`
}

type outPkgDesc struct {
	Pkg  string `yaml:"pkg"`
	Desc string `yaml:"desc,omitempty"`
}

type outImportPolicy struct {
	RelativePathMode string               `yaml:"relative-path-mode,omitempty"`
	Policies         map[string]outPolicy `yaml:"policies"`
}

func (p *plan) importPolicy(d *doc, s map[string]any, run map[string]any, use func(string, string, Status, string)) {
	out := &outImportPolicy{Policies: map[string]outPolicy{}}
	opts := importpolicy.Options{Policies: map[string]importpolicy.Policy{}}
	if m := loose(run["relative-path-mode"]); m != "" {
		out.RelativePathMode, opts.RelativePathMode = m, m
	}
	fail := func(format string, args ...any) {
		if d.err == nil {
			d.err = fmt.Errorf("%s: linters.settings.depguard: %s", d.path, fmt.Sprintf(format, args...))
		}
	}
	rs, isMap := stringKeys(s["rules"])
	if v, set := s["rules"]; set && v != nil && !isMap {
		fail("rules must be a mapping of rule names to rules")
	}
	names := make([]string, 0, len(rs))
	for n := range rs {
		names = append(names, n)
	}
	slices.Sort(names)
	for _, n := range names {
		body := rs[n]
		if body == nil {
			continue
		}
		rm, ok := stringKeys(body)
		if !ok {
			fail("rules.%s must be a mapping", n)
			continue
		}
		if len(rm) == 0 {
			continue
		}
		pol, op, err := readPolicy(n, rm)
		if err != nil {
			fail("%v", err)
			continue
		}
		key := strings.ToLower(n)
		if _, dup := out.Policies[key]; dup {
			continue
		}
		out.Policies[key], opts.Policies[key] = op, pol
	}
	if _, err := (importpolicy.Rule{}).Configure(opts); err != nil && d.err == nil {
		if p.v1 {
			fail("%v", err)
		} else {
			d.err = &golangcisettings.Error{Section: golangcisettings.Linters, Analyzer: "depguard", Text: err.Error()}
		}
	}
	p.policy = out
	use("depguard", importpolicy.Name, Migrated, "")
}

func readPolicy(name string, rm map[string]any) (importpolicy.Policy, outPolicy, error) {
	var pol importpolicy.Policy
	var op outPolicy
	if v, ok := rm["list-mode"]; ok && v != nil {
		str, isStr := v.(string)
		if !isStr {
			return pol, op, fmt.Errorf("rules.%s: %v is not a known list mode", name, v)
		}
		pol.ListMode, op.ListMode = str, str
	}
	files, err := looseList(rm["files"], false)
	if err != nil {
		return pol, op, fmt.Errorf("rules.%s.files: %w", name, err)
	}
	pol.Files, op.Files = files, files
	allow, err := looseList(rm["allow"], true)
	if err != nil {
		return pol, op, fmt.Errorf("rules.%s.allow: %w", name, err)
	}
	pol.Allow, op.Allow = allow, allow
	if v := rm["deny"]; v != nil {
		items, ok := v.([]any)
		if !ok {
			return pol, op, fmt.Errorf("rules.%s.deny must be a list", name)
		}
		for i, it := range items {
			em, ok := stringKeys(it)
			if !ok {
				return pol, op, fmt.Errorf("rules.%s.deny[%d] expected a map, got %T", name, i, it)
			}
			pkg, desc := loose(em["pkg"]), loose(em["desc"])
			pol.Deny = append(pol.Deny, importpolicy.Denied{Pkg: pkg, Desc: desc})
			op.Deny = append(op.Deny, outPkgDesc{Pkg: pkg, Desc: desc})
		}
	}
	return pol, op, nil
}

func stringKeys(v any) (map[string]any, bool) {
	switch m := v.(type) {
	case map[string]any:
		return m, true
	case map[any]any:
		out := make(map[string]any, len(m))
		for k, e := range m {
			out[fmt.Sprint(k)] = e
		}
		return out, true
	}
	return nil, false
}

func loose(v any) string {
	switch x := v.(type) {
	case nil:
		return ""
	case string:
		return x
	}
	return fmt.Sprint(v)
}

func looseList(v any, strictStrings bool) ([]string, error) {
	switch x := v.(type) {
	case nil:
		return nil, nil
	case string:
		return []string{x}, nil
	case []any:
		out := make([]string, 0, len(x))
		for _, e := range x {
			switch e.(type) {
			case map[string]any, []any:
				return nil, fmt.Errorf("expected a string, got %T", e)
			case nil:
				if strictStrings {
					return nil, fmt.Errorf("an entry is null")
				}
			}
			out = append(out, loose(e))
		}
		return out, nil
	}
	return nil, fmt.Errorf("expected a list of strings, got %T", v)
}
