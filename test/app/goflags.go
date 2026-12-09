package app

import (
	"fmt"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/versatile-sh/vxc/test/build"
)

type goFlags struct {
	vet           string
	tags          []string
	hasTags, race bool
	test          []string
	json, verbose bool
	wantEvents    bool
	fresh         bool
	workers       int
	pSet          bool
	env           []string
	cacheable     bool
	runs          map[string]string
	invalid       error
	envGoFlags    string
	pkgFlags
	measured
}

type pkgFlags struct {
	gcflags, asmflags, ldflags []string
	trimpath, trimpathSet      bool
	pgo                        string
	cmdline                    []string
}

func pkgFlag(add func(g *goFlags, v string)) flagRule {
	return flagRule{value: true, apply: func(g *goFlags, v string) bool { add(g, v); return true }}
}

type flagRule struct {
	value bool
	apply func(g *goFlags, v string) bool
}

func testArg(name string) flagRule {
	return flagRule{value: true, apply: func(g *goFlags, v string) bool { g.test = append(g.test, "-test."+name+"="+v); return true }}
}

var goTestFlags = map[string]flagRule{
	"tags": {value: true, apply: func(g *goFlags, v string) bool {
		g.tags, g.hasTags = strings.FieldsFunc(v, func(r rune) bool { return r == ',' || r == ' ' }), true
		return true
	}},
	"vet":   {value: true, apply: func(g *goFlags, v string) bool { g.vet = v; return true }},
	"race":  {apply: func(g *goFlags, v string) bool { g.race = v == "" || v == "true"; return true }},
	"json":  {apply: func(g *goFlags, _ string) bool { g.json = true; return true }},
	"v":     {apply: func(g *goFlags, _ string) bool { g.verbose = true; return true }},
	"short": {apply: func(g *goFlags, _ string) bool { g.test = append(g.test, "-test.short"); return true }},
	"count": {value: true, apply: func(g *goFlags, v string) bool { g.fresh = true; return v == "1" }},
	"p": {value: true, apply: func(g *goFlags, v string) bool {
		n, err := strconv.Atoi(v)
		g.workers, g.pSet = n, true
		return err == nil && n > 0
	}},
	"gcflags":  pkgFlag(func(g *goFlags, v string) { g.gcflags = append(g.gcflags, v) }),
	"asmflags": pkgFlag(func(g *goFlags, v string) { g.asmflags = append(g.asmflags, v) }),
	"ldflags":  pkgFlag(func(g *goFlags, v string) { g.ldflags = append(g.ldflags, v) }),
	"pgo":      pkgFlag(func(g *goFlags, v string) { g.pgo = v }),
	"trimpath": {apply: func(g *goFlags, v string) bool {
		b, err := strconv.ParseBool(v)
		g.trimpath, g.trimpathSet = v == "" || b, true
		return v == "" || err == nil
	}},
	"timeout":  testArg("timeout"),
	"run":      testArg("run"),
	"skip":     testArg("skip"),
	"parallel": testArg("parallel"),
	"cpu":      testArg("cpu"),
	"shuffle":  testArg("shuffle"),
}

func parseGoFlags(flags []string) goFlags {
	g := goFlags{workers: runtime.GOMAXPROCS(0), cacheable: true}

	for i := 0; i < len(flags); i++ {
		f := flags[i]
		name, val, hasVal := strings.Cut(strings.TrimLeft(f, "-"), "=")
		name = testAlias(name)
		if name == "args" {
			g.cacheable = false
			break
		}
		if !strings.HasPrefix(f, "-") {
			g.cacheable = false
			continue
		}
		rule, known := lookupFlag(name)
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

func compileOnly(flags []string) bool {
	for _, f := range flags {
		name, val, _ := strings.Cut(strings.TrimLeft(f, "-"), "=")
		if name == "args" {
			return false
		}
		if name == "c" && strings.HasPrefix(f, "-") && val != "false" {
			return true
		}
	}
	return false
}

var buildOnly = map[string]bool{"tags": true, "race": true, "vet": true, "gcflags": true, "asmflags": true, "ldflags": true, "pgo": true, "trimpath": true}

var testAliases = map[string]bool{
	"artifacts": true, "bench": true, "benchmem": true, "benchtime": true, "blockprofile": true, "blockprofilerate": true,
	"count": true, "coverprofile": true, "cpu": true, "cpuprofile": true, "failfast": true, "fullpath": true, "fuzz": true,
	"fuzzminimizetime": true, "fuzztime": true, "list": true, "memprofile": true, "memprofilerate": true, "mutexprofile": true,
	"mutexprofilefraction": true, "outputdir": true, "parallel": true, "run": true, "short": true, "shuffle": true, "skip": true,
	"timeout": true, "trace": true, "v": true,
}

func testAlias(name string) string {
	if short, ok := strings.CutPrefix(name, "test."); ok && testAliases[short] {
		return short
	}
	return name
}

func envTestFlags(goflags string) []string {
	var out []string
	for f := range strings.FieldsSeq(goflags) {
		name, _, _ := strings.Cut(strings.TrimLeft(f, "-"), "=")
		name = testAlias(name)
		if _, ok := lookupFlag(name); ok && strings.HasPrefix(f, "-") && !buildOnly[name] {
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
	g.envGoFlags = env["GOFLAGS"]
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

func stripped(envGoFlags string) []string {
	out := []string{"-ldflags=-s -w"}
	for _, f := range strings.Fields(envGoFlags) {
		name, val, _ := strings.Cut(strings.TrimLeft(strings.Trim(f, "'\""), "-"), "=")
		if name != "ldflags" {
			continue
		}
		if strings.ContainsAny(envGoFlags, "'\"") {
			return nil
		}
		out = append(out, "-ldflags="+val+" -s -w")
	}
	return out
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
	if g.fuzz != "" {
		out = append(out, "-fuzz="+g.fuzz)
	}
	if g.cover {
		out = append(out, "-cover")
	}
	if g.covermode != "" {
		out = append(out, "-covermode="+g.covermode)
	}
	if g.coverpkg != "" {
		out = append(out, "-coverpkg="+g.coverpkg)
	}
	for _, v := range g.gcflags {
		out = append(out, "-gcflags="+v)
	}
	for _, v := range g.asmflags {
		out = append(out, "-asmflags="+v)
	}
	if g.trimpathSet {
		out = append(out, "-trimpath="+strconv.FormatBool(g.trimpath))
	}
	if g.pgo != "" {
		out = append(out, "-pgo="+g.pgo)
	}
	return out
}

func (g goFlags) goBuild() []string {
	var out []string
	for _, f := range g.build() {
		name, v, _ := strings.Cut(f, "=")
		if t := strings.TrimSpace(v); (name == "-gcflags" || name == "-asmflags") && (t == "" || strings.HasPrefix(t, "-")) {
			for _, p := range g.cmdline {
				out = append(out, name+"="+p+"="+v)
			}
			continue
		}
		out = append(out, f)
	}
	return out
}

func (g goFlags) flagScope() []string {
	e, _ := nativeEnvFlags(g.envGoFlags)
	var out []string
	var envLd []string
	for _, f := range strings.Fields(g.envGoFlags) {
		if v, ok := strings.CutPrefix(strings.TrimLeft(f, "-"), "ldflags="); ok {
			envLd = append(envLd, v)
		}
	}
	compiled := len(e.gcflags) + len(e.asm) + len(g.gcflags) + len(g.asmflags)
	for i, v := range slices.Concat(e.gcflags, e.asm, g.gcflags, g.asmflags, envLd, g.ldflags) {
		v = strings.TrimSpace(v)
		pattern, _, scoped := strings.Cut(v, "=")
		pattern = strings.TrimSpace(pattern)
		switch {
		case v == "" || strings.HasPrefix(v, "-") || !scoped:
			if i < compiled {
				out = append(out, "cmdline="+strings.Join(g.cmdline, ","))
			}
		case build.RelativePattern(pattern):
			out = append(out, "cwd="+g.workDir)
		}
	}
	return slices.Compact(out)
}

func (g goFlags) linkArgs(envGoFlags string, profile bool) []string {
	out := stripped(envGoFlags)
	if profile && out != nil {
		out = nil
		for _, f := range strings.Fields(envGoFlags) {
			if v, ok := strings.CutPrefix(strings.TrimLeft(f, "-"), "ldflags="); ok {
				out = append(out, "-ldflags="+v)
			}
		}
	}
	for _, v := range g.ldflags {
		if !profile {
			v += " -s -w"
		}
		out = append(out, "-ldflags="+v)
	}
	return out
}
