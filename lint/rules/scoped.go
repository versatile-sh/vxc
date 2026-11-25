package rules

import (
	"slices"
	"sync"

	"github.com/versatile-sh/vxc/kit/port"
	"github.com/versatile-sh/vxc/lint/golang/shallow"
)

// BuildFor returns every syntax rule in its fixed order, configured with the options of cfg. A rule that an override gives
// options runs with the options that apply to each file; the others are built once. A nil cfg gives the defaults.
func BuildFor(cfg *Config) ([]port.SyntaxRule, error) {
	var o Options
	if cfg != nil {
		o = cfg.Options
		o.ImportPolicy.Dir = cfg.Dir
	}
	built, err := Build(o)
	if err != nil {
		return nil, err
	}
	for _, name := range cfg.OptionRules() {
		if i := slices.IndexFunc(built, func(r port.SyntaxRule) bool { return r.Name() == name }); i >= 0 {
			built[i] = scope(&scoped{cfg: cfg, idx: i, base: built[i]})
		}
	}
	return built, nil
}

type scoped struct {
	cfg   *Config
	idx   int
	base  port.SyntaxRule
	cache sync.Map
}

func (s *scoped) pick(f port.File) port.SyntaxRule {
	rel := s.cfg.Rel(f.Path)
	key := s.cfg.OptionsKey(rel)
	if key == "" {
		return s.base
	}
	if r, ok := s.cache.Load(key); ok {
		return r.(port.SyntaxRule)
	}
	o := s.cfg.OptionsFor(rel)
	o.ImportPolicy.Dir = s.cfg.Dir
	o.ImportPolicy.GoRoot = s.cfg.Options.ImportPolicy.GoRoot
	rules, err := Build(o)
	if err != nil {
		return s.base
	}
	s.cache.Store(key, rules[s.idx])
	return rules[s.idx]
}

func (s *scoped) Name() string { return s.base.Name() }

func (s *scoped) SilentOnGenerated() bool {
	g, ok := s.base.(port.GeneratedSilent)
	return ok && g.SilentOnGenerated()
}

func (s *scoped) Check(f port.File, report port.Report) { s.pick(f).Check(f, report) }

func (s *scoped) CheckStore(t shallow.Tree, report port.Report) bool {
	r := s.pick(t.File)
	if nr, ok := r.(shallow.NodeRule); ok {
		return shallow.RunNodes(nr, t, report)
	}
	return r.(shallow.Rule).CheckStore(t, report)
}

type scopedBody struct{ *scoped }

func (s scopedBody) Bodies(f port.File) port.Need { return s.pick(f).(port.BodyRule).Bodies(f) }

type scopedPackage struct{ *scoped }

func (s scopedPackage) CheckPackage(f port.File, report port.Report) {
	s.pick(f).(port.PackageRule).CheckPackage(f, report)
}

func (s scopedPackage) CheckPackageStore(t shallow.Tree, report port.Report) {
	s.pick(t.File).(shallow.PackageRule).CheckPackageStore(t, report)
}

type scopedBoth struct{ *scoped }

func (s scopedBoth) Bodies(f port.File) port.Need { return s.pick(f).(port.BodyRule).Bodies(f) }

func (s scopedBoth) CheckPackage(f port.File, report port.Report) {
	s.pick(f).(port.PackageRule).CheckPackage(f, report)
}

func scope(s *scoped) port.SyntaxRule {
	_, body := s.base.(port.BodyRule)
	_, pkg := s.base.(port.PackageRule)
	switch {
	case body && pkg:
		return scopedBoth{s}
	case body:
		return scopedBody{s}
	case pkg:
		return scopedPackage{s}
	}
	return s
}

func (s scopedBoth) CheckPackageStore(t shallow.Tree, report port.Report) {
	s.pick(t.File).(shallow.PackageRule).CheckPackageStore(t, report)
}

func (s *scoped) Refuse(f port.File) error {
	if _, ok := s.base.(port.Refuser); !ok {
		return nil
	}
	if r, ok := s.pick(f).(port.Refuser); ok {
		return r.Refuse(f)
	}
	return nil
}
