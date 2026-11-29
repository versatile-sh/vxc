package migrate

import (
	"fmt"
	"go/version"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/versatile-sh/vxc/lint/typedapi"
)

var goVersionPattern = sync.OnceValue(func() *regexp.Regexp {
	return regexp.MustCompile(`^v?([0-9]+(\.[0-9]+)*?)` +
		`(-([0-9]+[0-9A-Za-z\-~]*(\.[0-9A-Za-z\-~]+)*)|(-?([A-Za-z\-~]+[0-9A-Za-z\-~]*(\.[0-9A-Za-z\-~]+)*)))?` +
		`(\+([0-9A-Za-z\-~]+(\.[0-9A-Za-z\-~]+)*))??$`)
})

var trimPattern = sync.OnceValue(func() *regexp.Regexp { return regexp.MustCompile(`(\d\.\d+)(?:\.\d+|[a-z]+\d)`) })

func (p *plan) run(d *doc, m map[string]any, source string) int {
	run := d.obj(m, "run")
	code := looseInt(d, run, "run", "issues-exit-code", 1)
	looseInt(d, run, "run", "concurrency", 0)
	p.timeout = checkTimeout(d, run)
	checkChoice(d, run, "modules-download-mode", "invalid modules download path %s, only (mod|readonly|vendor) allowed", "mod", "readonly", "vendor")
	p.mod = d.str(run, "modules-download-mode")
	checkChoice(d, run, "relative-path-mode", "get base path: unknown relative path mode: %s", "gomod", "gitroot", "cfg", "wd")
	checkSortOrder(d, d.obj(m, "output"))
	p.keyNotes(d, m, source)
	if d.str(m, "version") == "2" {
		linters := d.obj(m, "linters")
		checkChoice(d, linters, "default", "unknown group: %s", "standard", "all", "none", "fast")
		checkFormatters(d, linters, d.obj(m, "formatters"))
		checkLintersEnabled(d, linters, d.obj(m, "formatters"))
	}
	if code != 1 && !p.delegateGaps {
		p.add(source, "run.issues-exit-code", "", Unsupported, "vxc.yml has no exit status setting: vxlint exits 1 on findings")
	}
	if goVersion := d.str(run, "go"); goVersion != "" && checkGoVersion(d, goVersion) && goAtLeast(goVersion, "1.22") {
		p.dropLoopclosure()
	}
	return code
}

func looseInt(d *doc, m map[string]any, section, key string, def int) int {
	v, ok := m[key]
	switch n := v.(type) {
	case nil:
		return def
	case bool:
		if n {
			return 1
		}
		return 0
	case int:
		return n
	case int64:
		return int(n)
	case float64:
		return int(n)
	case string:
		if n == "" {
			return 0
		}
		i, err := strconv.ParseInt(n, 0, 64)
		if err == nil {
			return int(i)
		}
		d.failf(key, "cannot parse '%s.%s' as int: %v", section, key, err)
		return def
	}
	if ok {
		d.failf(key, "'%s.%s' expected type 'int', got unconvertible type '%T', value: '%v'", section, key, v, v)
	}
	return def
}

func checkTimeout(d *doc, run map[string]any) time.Duration {
	switch v := run["timeout"].(type) {
	case bool:
		if v {
			return 1
		}
	case int:
		return time.Duration(v)
	case int64:
		return time.Duration(v)
	case float64:
		return time.Duration(v)
	case string:
		t, err := time.ParseDuration(v)
		if err != nil {
			msg, _, _ := strings.Cut(err.Error(), ` "`)
			d.failf("timeout", "error decoding 'run.timeout': %s", msg)
		}
		return t
	case nil:
	default:
		d.failf("timeout", "'run.timeout' expected type 'time.Duration', got unconvertible type '%T', value: '%v'", v, v)
	}
	return 0
}

func checkChoice(d *doc, m map[string]any, key, format string, allowed ...string) {
	if v := d.str(m, key); v != "" && !slices.Contains(allowed, v) {
		d.failf(key, format, v)
	}
}

var formatterNames = []string{"gci", "gofmt", "gofumpt", "goimports", "golines", "swaggo"}

func checkFormatters(d *doc, linters, formatters map[string]any) {
	for _, n := range d.strs(linters, "enable") {
		if slices.Contains(formatterNames, n) {
			d.failf("enable", "%s is a formatter", n)
		}
	}
	for _, n := range d.strs(formatters, "enable") {
		if !slices.Contains(formatterNames, n) {
			d.failf("enable", "%s is not a formatter", n)
		}
	}
}

func checkLintersEnabled(d *doc, linters, formatters map[string]any) {
	sel := selection{enable: d.strs(linters, "enable"), disable: d.strs(linters, "disable")}
	switch d.str(linters, "default") {
	case "none":
	case "all":
		sel.base = d.allLinters()
	case "fast":
		sel.base = d.fastLinters()
	default:
		sel.base = v2Default
	}
	if len(sel.names()) == 0 && len(d.strs(formatters, "enable")) == 0 {
		d.failf("linters", "no linters enabled")
	}
}

func checkSortOrder(d *doc, output map[string]any) {
	var seen []string
	for _, e := range d.list(output, "sort-order") {
		name := fmt.Sprint(e)
		switch {
		case !slices.Contains([]string{"linter", "file", "severity"}, name):
			d.failf("sort-order", "unsupported sort-order name %q", name)
		case slices.Contains(seen, name):
			d.failf("sort-order", "the sort-order name %q is repeated several times", name)
		}
		seen = append(seen, name)
	}
}

func trimGoVersion(v string) string {
	if m := trimPattern().FindStringSubmatch(v); m != nil {
		return m[1]
	}
	return v
}

type goVer struct {
	segments []int64
	pre      string
}

func parseGoVersion(v string) (goVer, bool) {
	m := goVersionPattern().FindStringSubmatch(v)
	if m == nil {
		return goVer{}, false
	}
	var out goVer
	for s := range strings.SplitSeq(m[1], ".") {
		n, err := strconv.ParseInt(s, 10, 64)
		if err != nil {
			return goVer{}, false
		}
		out.segments = append(out.segments, n)
	}
	out.pre = m[7]
	if out.pre == "" {
		out.pre = m[4]
	}
	return out, true
}

func (a goVer) less(b goVer) bool {
	for i := range max(len(a.segments), len(b.segments), 3) {
		x, y := segment(a.segments, i), segment(b.segments, i)
		if x != y {
			return x < y
		}
	}
	return a.pre != "" && b.pre == ""
}

func segment(s []int64, i int) int64 {
	if i < len(s) {
		return s[i]
	}
	return 0
}

func checkGoVersion(d *doc, v string) bool {
	target, ok := parseGoVersion(trimGoVersion(v))
	if !ok {
		d.failf("go", "malformed version: %s", trimGoVersion(v))
		return false
	}
	lang := version.Lang(runtime.Version())
	built, ok := parseGoVersion(strings.TrimPrefix(lang, "go"))
	if ok && built.less(target) {
		d.failf("go", "the Go language version (%s) used to build vxlint is lower than the targeted Go version (%s)", lang, v)
		return false
	}
	return true
}

func goAtLeast(v, limit string) bool {
	a, ok := parseGoVersion(v)
	b, _ := parseGoVersion(limit)
	return ok && !a.less(b)
}

func (p *plan) dropLoopclosure() {
	if i := slices.Index(p.typed, "govet"); i >= 0 {
		p.typed = slices.Delete(p.typed, i, i+1)
		for _, n := range typedapi.Groups()["govet"] {
			if !slices.Contains(p.typed, n) {
				p.typed = append(p.typed, n)
			}
		}
		slices.Sort(p.typed)
	}
	p.typed = slices.DeleteFunc(p.typed, func(n string) bool { return n == "loopclosure" })
}
