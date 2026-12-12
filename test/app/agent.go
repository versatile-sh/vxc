package app

import (
	"encoding/json"
	"fmt"
	"io"
	"math"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
)

const (
	maxMessageLines = 10
	maxLineBytes    = 240
	maxFrames       = 3
	maxBuildErrors  = 20
)

// Counts is the number of tests that passed, failed and were skipped in a run, subtests included.
type Counts struct {
	Passed  int `json:"passed"`
	Failed  int `json:"failed"`
	Skipped int `json:"skipped"`
}

// Failure is one failed test, package or build: where it is, what it said and the command that reruns only it.
type Failure struct {
	Kind    string `json:"kind"`
	Package string `json:"package"`
	Test    string `json:"test,omitempty"`
	File    string `json:"file,omitempty"`
	Line    int    `json:"line,omitempty"`
	Message string `json:"message"`
	Rerun   string `json:"rerun"`
}

// Run is what vxtest keeps of a run for vxtest last: the failures, their go test text and the numbers of the final summary.
type Run struct {
	Schema   string    `json:"schema"`
	Version  int       `json:"version"`
	Exit     int       `json:"exit"`
	Wall     float64   `json:"wall_seconds"`
	All      bool      `json:"all,omitempty"`
	Selected []string  `json:"selected"`
	Counts   *Counts   `json:"counts,omitempty"`
	Failures []Failure `json:"failures"`
	Text     string    `json:"text,omitempty"`
	Note     string    `json:"note,omitempty"`
}

// SummarySchema is the version tag of the agent format's final JSON line.
const SummarySchema = "vxtest.summary/v1"

// RunSchema is the version tag of the last-run record.
const RunSchema = "vxtest.run/v1"

// Summary is the final JSON line of the agent format.
type Summary struct {
	Schema string `json:"schema"`
	*Counts
	Selected []string `json:"selected"`
	All      bool     `json:"all,omitempty"`
	Wall     float64  `json:"wall_seconds"`
	Exit     int      `json:"exit"`
}

// RunContext is where a run happened: the repository root, the working directory and the directory of each package.
type RunContext struct {
	Root string
	Cwd  string
	Dirs map[string]string
}

type testRec struct {
	name   string
	out    []string
	status string
}

type pkgRec struct {
	name      string
	tests     []*testRec
	byName    map[string]*testRec
	out       []string
	build     []string
	buildFail bool
	status    string
	elapsed   float64
	evs       []event
}

var (
	testLine  = sync.OnceValue(func() *regexp.Regexp { return regexp.MustCompile(`^\s*(\S+\.go):(\d+)(?::\d+)?: `) })
	buildLine = sync.OnceValue(func() *regexp.Regexp { return regexp.MustCompile(`^(\S+\.go):(\d+)(?::(\d+))?: (.*)$`) })
	frameLine = sync.OnceValue(func() *regexp.Regexp { return regexp.MustCompile(`^\t(\S+\.go):(\d+)`) })
	noiseLine = sync.OnceValue(func() *regexp.Regexp {
		return regexp.MustCompile(`^(=== (RUN|PAUSE|CONT|NAME)|--- (FAIL|PASS|SKIP)|FAIL\t|FAIL$|PASS$|exit status \d+$)`)
	})
)

func pkgOf(e event) string {
	if e.Package != "" {
		return e.Package
	}
	p, _, _ := strings.Cut(e.ImportPath, " ")
	return p
}

// FailuresOf reads a go test -json stream and returns the test counts and the failures, in package order of first sight.
func FailuresOf(stream []byte, rc RunContext) (Counts, []Failure, string) {
	var counts Counts
	pkgs := map[string]*pkgRec{}
	var order []string
	get := func(name string) *pkgRec {
		if pkgs[name] == nil {
			pkgs[name] = &pkgRec{name: name, byName: map[string]*testRec{}}
			order = append(order, name)
		}
		return pkgs[name]
	}
	for _, e := range events(stream) {
		name := pkgOf(e)
		if name == "" {
			continue
		}
		p := get(name)
		p.evs = append(p.evs, e)
		switch e.Action {
		case "build-output":
			p.build = append(p.build, strings.TrimRight(e.Output, "\n"))
		case "build-fail":
			p.buildFail = true
		case "output":
			if e.Test == "" {
				p.out = append(p.out, e.Output)
				continue
			}
			t := p.test(e.Test)
			t.out = append(t.out, e.Output)
		case "pass", "fail", "skip":
			if e.Test == "" {
				p.status, p.elapsed = e.Action, e.Elapsed
				continue
			}
			p.test(e.Test).status = e.Action
			switch e.Action {
			case "pass":
				counts.Passed++
			case "fail":
				counts.Failed++
			default:
				counts.Skipped++
			}
		}
	}
	var failures []Failure
	var text strings.Builder
	for _, name := range order {
		p := pkgs[name]
		if p.status != "fail" && !p.buildFail {
			continue
		}
		failures = append(failures, p.failures(rc)...)
		text.Write(pkgText(p))
	}
	return counts, failures, text.String()
}

func pkgText(p *pkgRec) []byte {
	body := text(p.evs, false, false)
	return append(body, fmt.Sprintf("FAIL\t%s\t%.3fs\n", p.name, p.elapsed)...)
}

func (p *pkgRec) test(name string) *testRec {
	if t := p.byName[name]; t != nil {
		return t
	}
	t := &testRec{name: name}
	p.byName[name] = t
	p.tests = append(p.tests, t)
	return t
}

func (p *pkgRec) failures(rc RunContext) []Failure {
	if p.buildFail || (p.status == "fail" && len(p.tests) == 0 && len(p.build) > 0) {
		return p.buildFailures(rc)
	}
	var out []Failure
	for _, t := range p.tests {
		if t.status != "fail" || p.hasFailedChild(t) {
			continue
		}
		msg, file, line := describe(t.out, rc, rc.dir(p.name))
		out = append(out, Failure{Kind: "test", Package: p.name, Test: t.name, File: file, Line: line, Message: msg, Rerun: rerun(rc, p.name, t.name)})
	}
	if len(out) == 0 {
		msg, file, line := describe(p.out, rc, rc.dir(p.name))
		out = append(out, Failure{Kind: "package", Package: p.name, File: file, Line: line, Message: msg, Rerun: rerun(rc, p.name, "")})
	}
	return out
}

func (p *pkgRec) hasFailedChild(t *testRec) bool {
	for _, c := range p.tests {
		if c.status == "fail" && strings.HasPrefix(c.name, t.name+"/") {
			return true
		}
	}
	return false
}

func (p *pkgRec) buildFailures(rc RunContext) []Failure {
	var out []Failure
	var rest []string
	for _, l := range p.build {
		if strings.HasPrefix(l, "# ") {
			continue
		}
		m := buildLine().FindStringSubmatch(l)
		if m == nil {
			rest = append(rest, l)
			continue
		}
		line, _ := strconv.Atoi(m[2])
		if len(out) < maxBuildErrors {
			out = append(out, Failure{Kind: "build", Package: p.name, File: rc.file(rc.Cwd, m[1]), Line: line, Message: clip(m[4]), Rerun: rerun(rc, p.name, "")})
		}
	}
	if len(out) == 0 {
		msg := trimLines(rest)
		out = append(out, Failure{Kind: "build", Package: p.name, Message: msg, Rerun: rerun(rc, p.name, "")})
	}
	return out
}

func (rc RunContext) dir(pkg string) string {
	if d, ok := rc.Dirs[pkg]; ok {
		return d
	}
	return rc.Root
}

func (rc RunContext) file(base, name string) string {
	p := name
	if !filepath.IsAbs(p) {
		p = filepath.Join(base, p)
	}
	if rel, err := filepath.Rel(rc.Root, p); err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return filepath.ToSlash(rel)
	}
	return filepath.ToSlash(p)
}

func (rc RunContext) pkgArg(pkg string) string {
	d, ok := rc.Dirs[pkg]
	if !ok {
		return pkg
	}
	rel, err := filepath.Rel(rc.Root, d)
	if err != nil || rel == "." {
		return "."
	}
	return "./" + filepath.ToSlash(rel)
}

func rerun(rc RunContext, pkg, test string) string {
	if test == "" {
		return "vxtest " + rc.pkgArg(pkg)
	}
	parts := strings.Split(test, "/")
	for i, s := range parts {
		parts[i] = "^" + regexp.QuoteMeta(s) + "$"
	}
	return "vxtest " + rc.pkgArg(pkg) + " -- -run " + shellQuote(strings.Join(parts, "/"))
}

func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

func clip(s string) string {
	if len(s) > maxLineBytes {
		return s[:maxLineBytes] + "..."
	}
	return s
}

func trimLines(raw []string) string {
	var lines []string
	for _, chunk := range raw {
		for l := range strings.SplitSeq(strings.TrimRight(chunk, "\n"), "\n") {
			l = strings.TrimRight(l, " \t\r")
			if strings.TrimSpace(l) == "" || noiseLine().MatchString(strings.TrimLeft(l, " ")) {
				continue
			}
			lines = append(lines, clip(strings.TrimPrefix(l, "    ")))
		}
	}
	if len(lines) > maxMessageLines {
		extra := len(lines) - maxMessageLines
		lines = append(lines[:maxMessageLines:maxMessageLines], fmt.Sprintf("... %d more lines", extra))
	}
	return strings.Join(lines, "\n")
}

func describe(raw []string, rc RunContext, dir string) (string, string, int) {
	var all []string
	for _, chunk := range raw {
		for l := range strings.SplitSeq(strings.TrimRight(chunk, "\n"), "\n") {
			all = append(all, l)
		}
	}
	if i := slices.IndexFunc(all, func(l string) bool { return strings.HasPrefix(strings.TrimLeft(l, " "), "panic: ") }); i >= 0 {
		return describePanic(all[i:], rc)
	}
	for _, l := range all {
		if m := testLine().FindStringSubmatch(l); m != nil {
			n, _ := strconv.Atoi(m[2])
			msg := trimLines(raw)
			return msg, rc.file(dir, m[1]), n
		}
	}
	msg := trimLines(raw)
	return msg, "", 0
}

func describePanic(lines []string, rc RunContext) (string, string, int) {
	var head []string
	i := 0
	for ; i < len(lines) && !strings.HasPrefix(lines[i], "goroutine "); i++ {
		if strings.TrimSpace(lines[i]) != "" && len(head) < 4 {
			head = append(head, clip(strings.TrimSpace(lines[i])))
		}
	}
	var frames []string
	file, line := "", 0
	for ; i < len(lines) && len(frames) < maxFrames; i++ {
		m := frameLine().FindStringSubmatch(lines[i])
		if m == nil || !strings.HasPrefix(m[1], rc.Root+string(filepath.Separator)) || strings.Contains(m[1], "/vendor/") {
			continue
		}
		n, _ := strconv.Atoi(m[2])
		rel := rc.file(rc.Root, m[1])
		if file == "" {
			file, line = rel, n
		}
		fn := ""
		if i > 0 {
			fn = strings.TrimSpace(lines[i-1])
			if j := strings.LastIndexByte(fn, '('); j > 0 {
				fn = fn[:j]
			}
		}
		frames = append(frames, fmt.Sprintf("at %s:%d %s", rel, n, fn))
	}
	return strings.Join(append(head, frames...), "\n"), file, line
}

// RenderAgent writes the agent format of a run: one block per failure, then the summary as a single JSON line.
func RenderAgent(w io.Writer, r Run) error {
	for _, f := range r.Failures {
		head := "FAIL " + f.Package
		switch {
		case f.Kind == "build":
			head = "BUILD " + f.Package
		case f.Test != "":
			head += " " + f.Test
		}
		fmt.Fprintln(w, head)
		if f.File != "" {
			fmt.Fprintf(w, "at %s", f.File)
			if f.Line > 0 {
				fmt.Fprintf(w, ":%d", f.Line)
			}
			fmt.Fprintln(w)
		}
		for l := range strings.SplitSeq(f.Message, "\n") {
			if l != "" {
				fmt.Fprintln(w, "  "+l)
			}
		}
		fmt.Fprintln(w, "rerun: "+f.Rerun)
	}
	raw, err := json.Marshal(Summary{Schema: SummarySchema, Counts: r.Counts, Selected: r.Selected, All: r.All, Wall: math.Round(r.Wall*1000) / 1000, Exit: r.Exit})
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(w, "%s\n", raw)
	return err
}
