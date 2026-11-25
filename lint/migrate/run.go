package migrate

import (
	"go/version"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"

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
	code := issuesExitCode(d, run)
	if code != 1 && !p.delegateGaps {
		p.add(source, "run.issues-exit-code", "", Unsupported, "vxc.yml has no exit status setting: vxlint exits 1 on findings")
	}
	if goVersion := d.str(run, "go"); goVersion != "" && checkGoVersion(d, goVersion) && goAtLeast(goVersion, "1.22") {
		p.dropLoopclosure()
	}
	return code
}

func issuesExitCode(d *doc, run map[string]any) int {
	v, ok := run["issues-exit-code"]
	switch n := v.(type) {
	case nil:
		return 1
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
		d.failf("issues-exit-code", "cannot parse 'run.issues-exit-code' as int: %v", err)
		return 1
	}
	if ok {
		d.failf("issues-exit-code", "'run.issues-exit-code' expected type 'int', got unconvertible type '%T', value: '%v'", v, v)
	}
	return 1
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
	a, ok := parseGoVersion(trimGoVersion(v))
	b, _ := parseGoVersion(limit)
	return ok && !a.less(b)
}

func (p *plan) dropLoopclosure() {
	if i := slices.Index(p.typed, "govet"); i >= 0 {
		p.typed = slices.Delete(p.typed, i, i+1)
		for _, n := range typedapi.Groups["govet"] {
			if !slices.Contains(p.typed, n) {
				p.typed = append(p.typed, n)
			}
		}
		slices.Sort(p.typed)
	}
	p.typed = slices.DeleteFunc(p.typed, func(n string) bool { return n == "loopclosure" })
}
