package app

import (
	"fmt"
	"io"
	"maps"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/versatile-sh/vxc/kit/load"
)

const (
	summarySlowest   = 10
	summaryFailed    = 20
	summaryLines     = 12
	annotationLines  = 10
	annotationsLimit = 50
	packageCase      = "[package failed]"
	buildCase        = "[build failed]"
)

type ciCase struct {
	pkg     string
	name    string
	status  string
	elapsed float64
	output  string
	build   bool
}

type ciPackage struct {
	path    string
	dir     string
	elapsed float64
	failed  bool
	cached  bool
	cases   []ciCase
}

type ciSelection struct {
	known                 bool
	all                   bool
	selected, total       int
	selectedSec, totalSec float64
	base                  string
}

type ciStats struct {
	pkgs, cached            int
	passed, failed, skipped int
	failedPkgs              int
	seconds                 float64
}

type ciReport struct {
	junit, summary string
	always         bool
	annotate       bool
	root, workDir  string
	ran            bool
	sel            ciSelection
	stats          ciStats
	pkgs           []ciPackage
	slow           []ciCase
}

func newCIReport(o options, workDir string) *ciReport {
	annotate := o.annotations == "github" || o.annotations == "auto" && os.Getenv("GITHUB_ACTIONS") == "true"
	if o.dry || o.junit == "" && o.summaryFile == "" && !annotate {
		return nil
	}
	root := o.root
	if root == "" {
		root = workDir
	}
	return &ciReport{junit: o.junit, summary: o.summaryFile, always: o.junitAlways, annotate: annotate, root: root, workDir: workDir}
}

func (c *ciReport) wantsEvents() bool {
	return c != nil && (c.junit != "" || c.summary != "")
}

func (c *ciReport) setPlan(plan Plan) {
	if c == nil {
		return
	}
	c.sel = ciSelection{known: true, all: plan.Result.All, selected: len(plan.Result.Selected), total: plan.Result.Total, base: plan.Base}
	if plan.Cost != nil {
		c.sel.selectedSec, c.sel.totalSec = plan.Cost.SelectedSeconds, plan.Cost.TotalSeconds
	}
}

func (c *ciReport) add(p *load.Package, r outcome) {
	if c == nil {
		return
	}
	c.ran = true
	if !c.wantsEvents() && !r.failed {
		return
	}
	c.fold(parsePackage(p.ImportPath, p.Dir, r))
}

func (c *ciReport) fold(pkg ciPackage) {
	c.stats.pkgs++
	c.stats.seconds += pkg.elapsed
	if pkg.cached {
		c.stats.cached++
	}
	if pkg.failed {
		c.stats.failedPkgs++
	}
	kept := pkg.cases[:0:0]
	for _, tc := range pkg.cases {
		switch tc.status {
		case "pass":
			c.stats.passed++
			c.slow = slowest(c.slow, tc)
		case "fail":
			c.stats.failed++
		case "skip":
			c.stats.skipped++
		}
		if tc.status != "pass" || c.junit != "" {
			kept = append(kept, tc)
		}
	}
	pkg.cases = kept
	if len(pkg.cases) > 0 || pkg.failed {
		c.pkgs = append(c.pkgs, pkg)
	}
}

func slowest(top []ciCase, tc ciCase) []ciCase {
	if len(top) == summarySlowest && tc.elapsed <= top[len(top)-1].elapsed {
		return top
	}
	i, _ := slices.BinarySearchFunc(top, tc, func(a, b ciCase) int {
		switch {
		case a.elapsed > b.elapsed:
			return -1
		case a.elapsed < b.elapsed:
			return 1
		}
		return 0
	})
	top = slices.Insert(top, i, tc)
	if len(top) > summarySlowest {
		top = top[:summarySlowest]
	}
	return top
}

func (c *ciReport) finish(stderr io.Writer) {
	if c == nil {
		return
	}
	if c.junit != "" && (c.ran || c.always) {
		if err := writeAtomic(c.junit, junitXML(c.pkgs)); err != nil {
			fmt.Fprintln(stderr, "vxtest: warning: junit:", err)
		}
	}
	if c.summary != "" && (c.ran || c.sel.known) {
		if err := writeSummary(c.summary, []byte(c.markdown())); err != nil {
			fmt.Fprintln(stderr, "vxtest: warning: summary:", err)
		}
	}
	if c.annotate {
		for _, line := range c.annotations() {
			fmt.Fprintln(stderr, line)
		}
	}
}

func writeAtomic(file string, body []byte) error {
	if err := os.MkdirAll(filepath.Dir(file), 0o750); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(file), ".vxtest-report-")
	if err != nil {
		return err
	}
	_, werr := tmp.Write(body)
	if err := tmp.Close(); werr == nil {
		werr = err
	}
	if werr == nil {
		werr = os.Rename(tmp.Name(), file)
	}
	if werr != nil {
		os.Remove(tmp.Name())
	}
	return werr
}

func writeSummary(file string, body []byte) error {
	step := os.Getenv("GITHUB_STEP_SUMMARY")
	if step == "" || filepath.Clean(step) != filepath.Clean(file) {
		return writeAtomic(file, body)
	}
	f, err := os.OpenFile(file, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	_, werr := f.Write(body)
	if err := f.Close(); werr == nil {
		werr = err
	}
	return werr
}

func parsePackage(pkgPath, dir string, r outcome) ciPackage {
	pkg := ciPackage{path: pkgPath, dir: dir, failed: r.failed, cached: strings.HasPrefix(r.summary, "ok  \t"+pkgPath+"\t(cached)")}
	open := map[string]*strings.Builder{}
	var pkgOut, build strings.Builder
	sink := func(test string) *strings.Builder {
		if open[test] == nil {
			open[test] = &strings.Builder{}
		}
		return open[test]
	}
	for _, e := range events(r.output) {
		switch e.Action {
		case "build-output":
			build.WriteString(e.Output)
		case "output":
			if e.Test == "" {
				pkgOut.WriteString(e.Output)
			} else {
				sink(e.Test).WriteString(e.Output)
			}
		case "pass", "fail", "skip":
			if e.Test == "" {
				pkg.elapsed = e.Elapsed
				pkg.failed = pkg.failed || e.Action == "fail"
				continue
			}
			tc := ciCase{pkg: pkgPath, name: e.Test, status: e.Action, elapsed: e.Elapsed}
			if e.Action != "pass" && open[e.Test] != nil {
				tc.output = cleanOutput(open[e.Test].String())
			}
			delete(open, e.Test)
			pkg.cases = append(pkg.cases, tc)
		}
	}
	if pkg.failed && !slices.ContainsFunc(pkg.cases, func(tc ciCase) bool { return tc.status == "fail" }) {
		tc := ciCase{pkg: pkgPath, name: packageCase, status: "fail", output: cleanOutput(pkgOut.String())}
		if build.Len() > 0 {
			tc.name, tc.build, tc.output = buildCase, true, strings.TrimRight(build.String(), "\n")
		} else {
			for _, name := range slices.Sorted(maps.Keys(open)) {
				tc.output += cleanOutput(open[name].String())
			}
		}
		pkg.cases = append(pkg.cases, tc)
	}
	return pkg
}

func cleanOutput(s string) string {
	var kept []string
	for line := range strings.Lines(s) {
		t := strings.TrimLeft(line, " \t")
		if strings.HasPrefix(t, "=== ") || strings.HasPrefix(t, "--- ") {
			continue
		}
		kept = append(kept, line)
	}
	return strings.TrimRight(strings.Join(kept, ""), "\n")
}

func (pkg ciPackage) leafFailures() []ciCase {
	var out []ciCase
	for _, tc := range pkg.cases {
		if tc.status != "fail" {
			continue
		}
		if !slices.ContainsFunc(pkg.cases, func(o ciCase) bool { return o.status == "fail" && strings.HasPrefix(o.name, tc.name+"/") }) {
			out = append(out, tc)
		}
	}
	return out
}

func firstLines(s string, n int) string {
	lines := strings.SplitN(s, "\n", n+1)
	if len(lines) > n {
		lines = append(lines[:n], "...")
	}
	return strings.Join(lines, "\n")
}

func (c *ciReport) markdown() string {
	var b strings.Builder
	verdict := "PASS"
	if c.stats.failedPkgs > 0 || c.stats.failed > 0 {
		verdict = "FAIL"
	}
	fmt.Fprintf(&b, "## vxtest: %s\n\n", verdict)
	switch {
	case c.sel.known && !c.sel.all:
		fmt.Fprintf(&b, "- Selection: %d of %d packages", c.sel.selected, c.sel.total)
		if c.sel.totalSec > 0 {
			fmt.Fprintf(&b, ", %.0f%% of the recorded test time (%.1fs of %.1fs)", 100*c.sel.selectedSec/c.sel.totalSec, c.sel.selectedSec, c.sel.totalSec)
		}
		if c.sel.base != "" {
			fmt.Fprintf(&b, ", against `%s`", c.sel.base)
		}
		b.WriteString("\n")
	default:
		b.WriteString("- Selection: every package\n")
	}
	fmt.Fprintf(&b, "- Packages: %d with results, %d failed, %d from the cache\n", c.stats.pkgs, c.stats.failedPkgs, c.stats.cached)
	fmt.Fprintf(&b, "- Tests: %d passed, %d failed, %d skipped, %.1fs of test time\n", c.stats.passed, c.stats.failed, c.stats.skipped, c.stats.seconds)
	var failed []ciCase
	for _, pkg := range c.pkgs {
		failed = append(failed, pkg.leafFailures()...)
	}
	if len(failed) > 0 {
		b.WriteString("\n### Failed tests\n")
		for i, tc := range failed {
			if i == summaryFailed {
				fmt.Fprintf(&b, "\n%d more not listed\n", len(failed)-summaryFailed)
				break
			}
			fmt.Fprintf(&b, "\n`%s` in `%s`\n", tc.name, tc.pkg)
			if tc.output != "" {
				fence := fenceFor(tc.output)
				fmt.Fprintf(&b, "\n%s\n%s\n%s\n", fence, firstLines(tc.output, summaryLines), fence)
			}
		}
	}
	if len(c.slow) > 0 {
		b.WriteString("\n### Slowest tests\n\n| Test | Package | Time |\n|---|---|---|\n")
		for _, tc := range c.slow {
			fmt.Fprintf(&b, "| `%s` | `%s` | %.2fs |\n", cell(tc.name), cell(tc.pkg), tc.elapsed)
		}
	}
	return b.String()
}

func cell(s string) string {
	return strings.NewReplacer("|", "\\|", "`", "'", "\n", " ").Replace(s)
}

func fenceFor(s string) string {
	longest, run := 0, 0
	for _, r := range s {
		if r == '`' {
			run++
			longest = max(longest, run)
		} else {
			run = 0
		}
	}
	return strings.Repeat("`", max(3, longest+1))
}

var (
	testSite  = sync.OnceValue(func() *regexp.Regexp { return regexp.MustCompile(`^\s+([^\s:/\\]+\.go):(\d+):`) })
	buildSite = sync.OnceValue(func() *regexp.Regexp { return regexp.MustCompile(`^(\S+?\.go):(\d+)(?::\d+)?:`) })
	stackSite = sync.OnceValue(func() *regexp.Regexp { return regexp.MustCompile(`^\t(/\S+?\.go):(\d+)`) })
)

func (c *ciReport) annotations() []string {
	var out []string
	for _, pkg := range c.pkgs {
		for _, tc := range pkg.leafFailures() {
			out = append(out, c.annotation(pkg, tc))
		}
	}
	if n := len(out) - annotationsLimit; n > 0 {
		out = append(out[:annotationsLimit], fmt.Sprintf("::notice title=vxtest::%d more failures not annotated", n))
	}
	return out
}

func (c *ciReport) annotation(pkg ciPackage, tc ciCase) string {
	title := tc.name
	if strings.HasPrefix(title, "[") {
		title = pkg.path
	}
	file, line := c.locate(pkg, tc)
	props := "title=" + escapeProperty(title)
	if file != "" {
		props = "file=" + escapeProperty(file) + ",line=" + strconv.Itoa(line) + "," + props
	}
	msg := tc.output
	if msg == "" {
		msg = "failed"
	}
	return "::error " + props + "::" + escapeData(firstLines(msg, annotationLines))
}

func (c *ciReport) locate(pkg ciPackage, tc ciCase) (string, int) {
	for line := range strings.Lines(tc.output) {
		line = strings.TrimRight(line, "\n")
		var base, abs string
		var m []string
		switch {
		case tc.build:
			if m = buildSite().FindStringSubmatch(line); m != nil {
				base = m[1]
			}
		default:
			if m = testSite().FindStringSubmatch(line); m != nil {
				base = m[1]
			} else if m = stackSite().FindStringSubmatch(line); m != nil {
				abs = m[1]
			}
		}
		if m == nil {
			continue
		}
		n, _ := strconv.Atoi(m[2])
		switch {
		case abs != "":
		case filepath.IsAbs(base):
			abs = base
		case tc.build:
			abs = filepath.Join(c.workDir, base)
		default:
			abs = filepath.Join(pkg.dir, base)
		}
		if rel, ok := under(c.root, abs); ok {
			return path.Clean(filepath.ToSlash(rel)), n
		}
	}
	return "", 0
}

func under(root, abs string) (string, bool) {
	if rel, err := filepath.Rel(root, abs); err == nil && rel != "." && !strings.HasPrefix(rel, "..") {
		return rel, true
	}
	r, rerr := filepath.EvalSymlinks(root)
	a, aerr := filepath.EvalSymlinks(abs)
	if rerr != nil || aerr != nil {
		return "", false
	}
	rel, err := filepath.Rel(r, a)
	return rel, err == nil && rel != "." && !strings.HasPrefix(rel, "..")
}

func escapeData(s string) string {
	return strings.NewReplacer("%", "%25", "\r", "%0D", "\n", "%0A").Replace(s)
}

func escapeProperty(s string) string {
	return strings.NewReplacer("%", "%25", "\r", "%0D", "\n", "%0A", ":", "%3A", ",", "%2C").Replace(s)
}
