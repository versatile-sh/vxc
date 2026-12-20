package host

import (
	"flag"
	"fmt"
	"io"
	"maps"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"unsafe"

	"github.com/nishanths/exhaustive/passes/enumerated"
	"github.com/nishanths/exhaustive/passes/exhaustive"
	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/host/internal/shared"
	"github.com/versatile-sh/vxc/lint/typedapi"
)

type exhaustiveConfig struct {
	check            string
	explicit         bool
	defaultSignifies bool
	defaultRequired  bool
	caseNilRequired  bool
	onlyIota         bool
	disregardBitwise bool
	packageScopeOnly bool
	ignoreConstants  []string
	ignoreTypes      []string
	onlyTypes        []string
}

func (c exhaustiveConfig) key() string { return fmt.Sprintf("%#v", c) }

type exhaustiveGate struct {
	mu      sync.RWMutex
	applied string
}

var exhaustiveFlags = &exhaustiveGate{}

func (g *exhaustiveGate) guard(c exhaustiveConfig, run func(*analysis.Pass) (any, error)) func(*analysis.Pass) (any, error) {
	key := c.key()
	return func(pass *analysis.Pass) (any, error) {
		for {
			g.mu.RLock()
			if g.applied == key {
				defer g.mu.RUnlock()
				return run(pass)
			}
			g.mu.RUnlock()
			if err := g.apply(c, key); err != nil {
				return nil, err
			}
		}
	}
}

func (g *exhaustiveGate) apply(c exhaustiveConfig, key string) error {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.applied == key {
		return nil
	}
	g.applied = ""
	if err := applyExhaustiveFlags(c); err != nil {
		return err
	}
	g.applied = key
	return nil
}

func applyExhaustiveFlags(c exhaustiveConfig) error {
	set := func(f *flag.FlagSet, name, value string) error {
		if err := f.Set(name, value); err != nil {
			return fmt.Errorf("flag -%s: %w", name, err)
		}
		return nil
	}
	b := strconv.FormatBool
	for _, kv := range [][2]string{
		{"e", b(c.explicit)}, {"d", b(c.defaultSignifies)}, {"defrequire", b(c.defaultRequired)}, {"casenil", b(c.caseNilRequired)},
		{"check", c.check}, {"g", "false"},
	} {
		if err := set(&exhaustive.Analyzer.Flags, kv[0], kv[1]); err != nil {
			return err
		}
	}
	for _, kv := range [][2]string{{"i", b(c.onlyIota)}, {"B", b(c.disregardBitwise)}, {"p", b(c.packageScopeOnly)}} {
		if err := set(&enumerated.Analyzer.Flags, kv[0], kv[1]); err != nil {
			return err
		}
	}
	for name, values := range map[string][]string{"constignore": c.ignoreConstants, "typeignore": c.ignoreTypes, "typeonly": c.onlyTypes} {
		if err := resetRepeatedFlag(exhaustive.Analyzer.Flags.Lookup(name)); err != nil {
			return err
		}
		for _, v := range values {
			if err := set(&exhaustive.Analyzer.Flags, name, v); err != nil {
				return err
			}
		}
	}
	return nil
}

func resetRepeatedFlag(f *flag.Flag) error {
	v := reflect.ValueOf(f.Value)
	if v.Kind() != reflect.Pointer || v.Elem().Kind() != reflect.Struct {
		return fmt.Errorf("flag -%s is not a repeated flag", f.Name)
	}
	v = v.Elem()
	for _, name := range []string{"raw", "values"} {
		field := v.FieldByName(name)
		if !field.IsValid() {
			return fmt.Errorf("flag -%s has no field %s", f.Name, name)
		}
		reflect.NewAt(field.Type(), unsafe.Pointer(field.UnsafeAddr())).Elem().SetZero()
	}
	return nil
}

func exhaustiveLinter(s typedapi.ExhaustiveSettings) (*analysis.Analyzer, error) {
	c, err := newExhaustiveConfig(s)
	if err != nil {
		return nil, err
	}
	enum := *enumerated.Analyzer
	enum.Run = exhaustiveFlags.guard(c, enumerated.Analyzer.Run)
	ex := *exhaustive.Analyzer
	ex.Requires = slices.Clone(exhaustive.Analyzer.Requires)
	for i, r := range ex.Requires {
		if r == enumerated.Analyzer {
			ex.Requires[i] = &enum
		}
	}
	ex.Run = exhaustiveFlags.guard(c, func(pass *analysis.Pass) (any, error) {
		p := *pass
		p.ResultOf = maps.Clone(pass.ResultOf)
		p.ResultOf[enumerated.Analyzer] = pass.ResultOf[&enum]
		return exhaustive.Analyzer.Run(&p)
	})
	return &ex, nil
}

func newExhaustiveConfig(s typedapi.ExhaustiveSettings) (exhaustiveConfig, error) {
	c := exhaustiveConfig{
		check:            "switch",
		explicit:         s.ExplicitExhaustive || s.ExplicitExhaustiveSwitch || s.ExplicitExhaustiveMap,
		defaultSignifies: s.DefaultSignifiesExhaustive,
		defaultRequired:  s.DefaultCaseRequired,
		caseNilRequired:  s.CaseNilRequired,
		onlyIota:         s.OnlyIotaConstants,
		disregardBitwise: s.DisregardConstantsBitwise,
		packageScopeOnly: s.PackageScopeOnly,
		ignoreConstants:  s.IgnoreConstants,
		ignoreTypes:      s.IgnoreTypes,
		onlyTypes:        s.OnlyTypes,
	}
	if len(s.Check) > 0 {
		elems := make([]string, len(s.Check))
		for i, e := range s.Check {
			if e == "map" {
				_, _ = io.WriteString(shared.Warnings, "exhaustive: the value 'map' has been replaced by 'mapliteral'.\n")
				e = "mapliteral"
			}
			if !slices.Contains([]string{"switch", "mapliteral", "typeswitch"}, e) {
				return c, fmt.Errorf("invalid value for flag -check: unknown element %q", e)
			}
			elems[i] = e
		}
		c.check = strings.Join(elems, ",")
	}
	if s.IgnoreEnumMembers != "" {
		c.ignoreConstants = append(slices.Clone(c.ignoreConstants), s.IgnoreEnumMembers)
	}
	if s.IgnoreEnumTypes != "" {
		c.ignoreTypes = append(slices.Clone(c.ignoreTypes), s.IgnoreEnumTypes)
	}
	for _, p := range slices.Concat(c.ignoreConstants, c.ignoreTypes, c.onlyTypes) {
		if _, err := regexp.Compile(p); err != nil {
			return c, err
		}
	}
	warnExhaustiveRenames(s)
	return c, nil
}

func warnExhaustiveRenames(s typedapi.ExhaustiveSettings) {
	for _, r := range []struct {
		used     bool
		old, now string
	}{
		{s.ExplicitExhaustiveSwitch, "explicit-exhaustive-switch", "explicit-exhaustive"},
		{s.ExplicitExhaustiveMap, "explicit-exhaustive-map", "explicit-exhaustive"},
		{s.IgnoreEnumMembers != "", "ignore-enum-members", "ignore-constants"},
		{s.IgnoreEnumTypes != "", "ignore-enum-types", "ignore-types"},
	} {
		if r.used {
			fmt.Fprintf(shared.Warnings, "exhaustive: the option '%s' has been replaced by '%s'.\n", r.old, r.now)
		}
	}
}
