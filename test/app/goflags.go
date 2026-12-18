package app

import (
	"fmt"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/versatile-sh/vxc/kit/cache"
)

type goFlags struct {
	vet           string
	tags          []string
	hasTags, race bool
	test          []string
	json, verbose bool
	conv          converter
	fresh         bool
	workers       int
	split         int
	wholeKeys     map[string]cache.Key
	pSet          bool
	env           []string
	goroot        string
	cacheable     bool
	keepEvents    bool
	brief         bool
	runs          map[string]string
	invalid       error
	envFlags      string
	cmdPkgs       []string
	cover         coverFlags
	extra         extraFlags
}

type flagRule struct {
	value bool
	apply func(g *goFlags, v string) bool
}

func testArg(name string) flagRule {
	return flagRule{value: true, apply: func(g *goFlags, v string) bool { g.test = append(g.test, "-test."+name+"="+v); return true }}
}

var goTestFlags = sync.OnceValue(func() map[string]flagRule {
	return map[string]flagRule{
		"tags": {value: true, apply: func(g *goFlags, v string) bool {
			g.tags, g.hasTags = strings.FieldsFunc(v, func(r rune) bool { return r == ',' || r == ' ' }), true
			return true
		}},
		"vet":  {value: true, apply: func(g *goFlags, v string) bool { g.vet = v; return true }},
		"race": {apply: func(g *goFlags, v string) bool { b, ok := boolValue(v); g.race = b; return ok }},
		"json": {apply: func(g *goFlags, v string) bool { b, ok := boolValue(v); g.json = b; return ok }},
		"v":    {apply: func(g *goFlags, v string) bool { b, ok := boolValue(v); g.verbose = b; return ok }},
		"short": {apply: func(g *goFlags, v string) bool {
			b, ok := boolValue(v)
			if b {
				g.test = append(g.test, "-test.short")
			}
			return ok
		}},
		"count": {value: true, apply: func(g *goFlags, v string) bool { g.fresh = true; return v == "1" }},
		"p": {value: true, apply: func(g *goFlags, v string) bool {
			n, err := strconv.Atoi(v)
			g.workers, g.pSet = n, true
			return err == nil && n > 0
		}},
		"cover": {apply: func(g *goFlags, v string) bool { b, ok := boolValue(v); g.cover.on = g.cover.on || b; return ok }},
		"covermode": {value: true, apply: func(g *goFlags, v string) bool {
			g.cover.on, g.cover.mode, g.cover.asked = true, v, true
			return v == "set" || v == "count" || v == "atomic"
		}},
		"coverpkg": {value: true, apply: func(g *goFlags, v string) bool {
			g.cover.on, g.cover.patterns = true, strings.Split(v, ",")
			return v != ""
		}},
		"coverprofile": {value: true, apply: func(g *goFlags, v string) bool { g.cover.on, g.cover.profile = true, v; return v != "" }},
		"bench": {value: true, apply: func(g *goFlags, v string) bool {
			g.extra.bench = true
			return extraArg("bench", false, nil).apply(g, v)
		}},
		"benchtime": extraArg("benchtime", false, isBenchtime),
		"benchmem": {apply: func(g *goFlags, v string) bool {
			b, ok := boolValue(v)
			g.extra.on = true
			g.test = append(g.test, "-test.benchmem="+strconv.FormatBool(b))
			return ok
		}},
		"cpuprofile":           extraArg("cpuprofile", true, nil),
		"memprofile":           extraArg("memprofile", true, nil),
		"memprofilerate":       extraArg("memprofilerate", false, isRate),
		"blockprofile":         extraArg("blockprofile", true, nil),
		"blockprofilerate":     extraArg("blockprofilerate", false, isRate),
		"mutexprofile":         extraArg("mutexprofile", true, nil),
		"mutexprofilefraction": extraArg("mutexprofilefraction", false, isRate),
		"trace":                extraArg("trace", true, nil),
		"fuzz": {value: true, apply: func(g *goFlags, v string) bool {
			g.extra.on, g.extra.fuzz, g.extra.bench = true, v, true
			g.test = append(g.test, "-test.fuzz="+v)
			return v != ""
		}},
		"fuzztime":         extraArg("fuzztime", false, isBenchtime),
		"fuzzminimizetime": extraArg("fuzzminimizetime", false, isBenchtime),
		"outputdir":        {value: true, apply: func(g *goFlags, v string) bool { g.cover.outdir = v; return v != "" }},
		"timeout":          testArg("timeout"),
		"run":              testArg("run"),
		"skip":             testArg("skip"),
		"parallel":         testArg("parallel"),
		"cpu":              testArg("cpu"),
		"shuffle": {value: true, apply: func(g *goFlags, v string) bool {
			g.fresh = true
			return testArg("shuffle").apply(g, v)
		}},
	}
})

func boolValue(v string) (value, ok bool) {
	if v == "" {
		return true, true
	}
	b, err := strconv.ParseBool(v)
	return b, err == nil
}

func parseGoFlags(flags []string) goFlags {
	g := goFlags{workers: runtime.GOMAXPROCS(0), cacheable: true}

	for i := 0; i < len(flags); i++ {
		f := flags[i]
		name, val, hasVal := strings.Cut(strings.TrimLeft(f, "-"), "=")
		if name == "args" {
			g.cacheable = false
			break
		}
		if !strings.HasPrefix(f, "-") {
			g.cacheable = false
			continue
		}
		rule, known := goTestFlags()[name]
		if rule.value && !hasVal && i+1 < len(flags) {
			i++
			val = flags[i]
		}
		if !known || !rule.apply(&g, val) {
			g.cacheable = false
		}
	}
	if !hasTimeout(g.test) {
		g.test = append(g.test, "-test.timeout=10m0s")
	}
	g.test = append(g.test, "-test.paniconexit0", "-test.v=test2json")
	if g.verbose {
		g.test = append(g.test, "-test.v=true")
	}
	g.invalid = badTimeout(g.test)
	g.settleCover(g.race)
	g.settleExtra()
	return g
}

func badTimeout(args []string) error {
	for _, a := range args {
		if v, ok := strings.CutPrefix(a, "-test.timeout="); ok {
			if _, err := time.ParseDuration(v); err != nil {
				return fmt.Errorf("invalid value %q for flag -timeout: parse error", v)
			}
		}
	}
	return nil
}

func (g goFlags) timeout() time.Duration {
	var d time.Duration
	for _, a := range g.test {
		if v, ok := strings.CutPrefix(a, "-test.timeout="); ok {
			d, _ = time.ParseDuration(v)
		}
	}
	return d
}

func (g goFlags) deadline() time.Duration {
	if g.extra.bench || g.extra.fuzz != "" {
		return 0
	}
	return g.timeout()
}

func compileOnly(flags []string) bool {
	for _, f := range flags {
		name, val, _ := strings.Cut(strings.TrimLeft(f, "-"), "=")
		if name == "args" {
			return false
		}
		if b, _ := boolValue(val); name == "c" && strings.HasPrefix(f, "-") && b {
			return true
		}
	}
	return false
}

var buildOnly = map[string]bool{"tags": true, "race": true, "vet": true}

func envTestFlags(goflags string) []string {
	var out []string
	for f := range strings.FieldsSeq(goflags) {
		name, _, _ := strings.Cut(strings.TrimLeft(f, "-"), "=")
		if _, ok := goTestFlags()[name]; ok && strings.HasPrefix(f, "-") && !buildOnly[name] {
			out = append(out, f)
		}
	}
	return out
}

func linkGoFlags(goflags string) string {
	if strings.ContainsAny(goflags, "'\"") {
		return goflags
	}
	run := envTestFlags(goflags)
	return strings.Join(slices.DeleteFunc(strings.Fields(goflags), func(f string) bool { return slices.Contains(run, f) }), " ")
}

func flagsFrom(env map[string]string, flags []string) goFlags {
	g := parseGoFlags(append(envTestFlags(env["GOFLAGS"]), flags...))
	g.envFlags = env["GOFLAGS"]
	if !g.race && parseGoFlags(append(strings.Fields(g.envFlags), flags...)).race {
		g.settleCover(true)
	}
	return g
}

func hasTimeout(args []string) bool {
	for _, a := range args {
		if strings.HasPrefix(a, "-test.timeout=") {
			return true
		}
	}
	return false
}

func (o options) stripped(envGoFlags string) []string {
	if o.debug {
		return nil
	}
	return stripped(envGoFlags)
}

func stripped(envGoFlags string) []string {
	user := ""
	for _, f := range strings.Fields(envGoFlags) {
		name, val, _ := strings.Cut(strings.TrimLeft(strings.Trim(f, "'\""), "-"), "=")
		if name != "ldflags" {
			continue
		}
		if strings.ContainsAny(envGoFlags, "'\"") || val != "" && !strings.HasPrefix(val, "-") {
			return nil
		}
		user = val + " "
	}
	return []string{"-ldflags=" + user + "-s -w"}
}

func (g goFlags) atOnce() []string {
	if !g.pSet {
		return nil
	}
	return []string{"-p=" + strconv.Itoa(g.workers)}
}

func (g goFlags) build() []string {
	var out []string
	if g.hasTags {
		out = append(out, "-tags="+strings.Join(g.tags, ","))
	}
	if g.race {
		out = append(out, "-race")
	}
	if g.vet != "" {
		out = append(out, "-vet="+g.vet)
	}
	return out
}

type coverFlags struct {
	on       bool
	mode     string
	asked    bool
	patterns []string
	profile  string
	outdir   string
	run      *coverRun
}

func (g *goFlags) settleCover(race bool) {
	if !g.cover.on {
		return
	}
	switch {
	case !g.cover.asked && race:
		g.cover.mode = "atomic"
	case !g.cover.asked:
		g.cover.mode = "set"
	case race && g.cover.mode != "atomic":
		g.cacheable = false
	}
}

func (g goFlags) coverBuild() []string {
	if !g.cover.on {
		return nil
	}
	out := []string{"-cover", "-covermode=" + g.cover.mode}
	if len(g.cover.patterns) > 0 {
		out = append(out, "-coverpkg="+strings.Join(g.cover.patterns, ","))
	}
	return out
}

func (g goFlags) keyArgs() []string {
	if g.cover.run == nil || g.cover.run.metaSum == "" {
		return g.test
	}
	return append(slices.Clone(g.test), "covermeta="+g.cover.run.metaSum)
}

func (g goFlags) coverSalt() []string {
	if !g.cover.on {
		return nil
	}
	out := []string{"cover=" + g.cover.mode, "coverpatterns=" + strings.Join(g.cover.patterns, ",")}
	if g.cover.run != nil {
		selected := slices.Clone(g.cover.run.selected)
		slices.Sort(selected)
		out = append(out, "coverselected="+strings.Join(selected, ","))
	}
	return out
}
