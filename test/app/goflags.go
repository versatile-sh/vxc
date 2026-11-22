package app

import (
	"runtime"
	"strconv"
	"strings"
)

type goFlags struct {
	vet           string
	tags          []string
	hasTags, race bool
	test          []string
	json, verbose bool
	fresh         bool
	workers       int
	pSet          bool
	env           []string
	cacheable     bool
	runs          map[string]string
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
		if name == "args" {
			g.cacheable = false
			break
		}
		if !strings.HasPrefix(f, "-") {
			g.cacheable = false
			continue
		}
		rule, known := goTestFlags[name]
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
	g.test = append(g.test, "-test.paniconexit0")
	g.test = append(g.test, "-test.v=test2json")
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
