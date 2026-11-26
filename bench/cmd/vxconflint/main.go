// Command vxconflint runs the testdata of every linter vxlint runs natively through vxlint and lists each difference
// from its annotations, and with -peer from golangci-lint; the testdata is read from the module cache.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	gscan "go/scanner"
	"go/token"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	tscan "text/scanner"
)

var (
	vxc    = flag.String("vxc", "", "vxc binary")
	work   = flag.String("work", "", "work dir")
	mod    = flag.String("mod", os.Getenv("GOMODCACHE"), "module cache")
	only   = flag.String("only", "", "comma list of linter names")
	filter = flag.String("filter", "", "substring of case name")
	goVer  = flag.String("go", "1.27", "go directive for gopath layouts")
	verb   = flag.Bool("v", false, "print every difference")
	extra  = flag.String("extra", "", "extra vxc flags")
	peer   = flag.Bool("peer", false, "also run golangci-lint and compare")
	lock   = flag.String("peer-lock", "", "lock file that serialises golangci-lint runs")
)

type note struct {
	file  string
	line  int
	raw   string
	match func(string) bool
}

type diag struct {
	File string `json:"file"`
	Line int    `json:"line"`
	Col  int    `json:"col"`
	Rule string `json:"rule"`
	Msg  string `json:"message"`
}

type caseDef struct {
	Linter   string
	Name     string
	Analyzer string
	Src      string
	Gopath   bool
	GoVer    string
	AnyMsg   bool
	Script   string
	GLFile   string
}

type result struct {
	Case     string
	Linter   string
	Notes    int
	Diags    int
	Matched  int
	Extra    []string
	Missing  []string
	Err      string
	PeerOnly []string
	VxOnly   []string
	PeerErr  string
}

func main() {
	flag.Parse()
	if *vxc == "" {
		fmt.Fprintln(os.Stderr, "vxconflint: -vxc is required")
		os.Exit(2)
	}
	*vxc, _ = filepath.Abs(*vxc)
	if *work == "" {
		dir, err := os.MkdirTemp("", "vxconflint")
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		defer os.RemoveAll(dir)
		*work = dir
	}
	if *mod == "" {
		out, _ := exec.CommandContext(context.Background(), "go", "env", "GOMODCACHE").Output()
		*mod = strings.TrimSpace(string(out))
	}
	cases := discover()
	sel := map[string]bool{}
	for _, s := range strings.Split(*only, ",") {
		if s != "" {
			sel[s] = true
		}
	}
	var results []result
	for _, c := range cases {
		if len(sel) > 0 && !sel[c.Linter] {
			continue
		}
		if *filter != "" && !strings.Contains(c.Name, *filter) {
			continue
		}
		results = append(results, run(c))
	}
	report(results)
}

var glLinters = strings.Fields("gochecknoinits forbidigo depguard nolintlint godoclint asciicheck bodyclose containedctx durationcheck errcheck errname goprintffuncname govet ineffassign misspell nilerr nosprintfhostport staticcheck unconvert unparam unused wastedassign revive gocritic gosec modernize errorlint usestdlibvars nakedret copyloopvar whitespace gochecksumtype loggercheck promlinter spancheck iotamixing testpackage")

func glDiscover() []caseDef {
	var out []caseDef
	root := filepath.Join(modDir("github.com/golangci/golangci-lint/v2", "v2.15.0"), "pkg/golinters")
	for _, l := range glLinters {
		files, _ := filepath.Glob(filepath.Join(root, l, "testdata", "*.go"))
		for _, f := range files {
			if b, _ := os.ReadFile(f); strings.HasPrefix(string(b), "//go:build ignore") {
				continue
			}
			out = append(out, caseDef{Linter: "gl:" + l, Name: filepath.Base(f), GLFile: f})
		}
	}
	return out
}

var argE = regexp.MustCompile(`-E\s*([a-z0-9,]+)`)
var cfgPath = regexp.MustCompile(`//golangcitest:config_path\s+(\S+)`)

func glSetup(c caseDef, dir string) (string, error) {
	b, err := os.ReadFile(c.GLFile)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	name := filepath.Base(c.GLFile)
	if err := os.WriteFile(filepath.Join(dir, name), b, 0o644); err != nil {
		return "", err
	}
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.com\n\ngo "+*goVer+"\n"), 0o644); err != nil {
		return "", err
	}
	var enable []string
	for _, line := range strings.Split(string(b), "\n") {
		if strings.HasPrefix(line, "//golangcitest:args") {
			for _, m := range argE.FindAllStringSubmatch(line, -1) {
				enable = append(enable, strings.Split(m[1], ",")...)
			}
		}
	}
	cfg := "version: \"2\"\n"
	if m := cfgPath.FindSubmatch(b); m != nil {
		p := string(m[1])
		p = strings.TrimPrefix(p, "testdata/")
		cb, err := os.ReadFile(filepath.Join(filepath.Dir(c.GLFile), p))
		if err != nil {
			return "", err
		}
		cfg = string(cb)
	}
	list := "[" + strings.Join(enable, ", ") + "]"
	if i := strings.Index(cfg, "\nlinters:\n"); i >= 0 || strings.HasPrefix(cfg, "linters:\n") {
		cfg = strings.Replace(cfg, "linters:\n", "linters:\n  default: none\n  enable: "+list+"\n", 1)
	} else {
		cfg += "linters:\n  default: none\n  enable: " + list + "\n"
	}
	if err := os.WriteFile(filepath.Join(dir, ".golangci.yml"), []byte(cfg), 0o644); err != nil {
		return "", err
	}
	return name, nil
}

func modDir(path, ver string) string {
	esc := ""
	for _, r := range path {
		if r >= 'A' && r <= 'Z' {
			esc += "!" + strings.ToLower(string(r))
		} else {
			esc += string(r)
		}
	}
	return filepath.Join(*mod, esc+"@"+ver)
}

func discover() []caseDef {
	var out []caseDef
	hs := modDir("honnef.co/go/tools", "v0.8.2")
	for _, fam := range []string{"staticcheck", "simple", "stylecheck", "quickfix"} {
		ents, _ := os.ReadDir(filepath.Join(hs, fam))
		for _, e := range ents {
			td := filepath.Join(hs, fam, e.Name(), "testdata")
			vers, err := os.ReadDir(td)
			if err != nil {
				continue
			}
			for _, v := range vers {
				if !v.IsDir() || !strings.HasPrefix(v.Name(), "go") {
					continue
				}
				out = append(out, caseDef{Linter: "staticcheck", Name: strings.ToUpper(e.Name()) + "/" + v.Name(),
					Analyzer: strings.ToUpper(e.Name()), Src: filepath.Join(td, v.Name()), GoVer: strings.TrimPrefix(v.Name(), "go")})
			}
		}
	}
	xt := modDir("golang.org/x/tools", "v0.53.0")
	govet := map[string]string{"composites": "composite", "copylocks": "copylock"}
	for _, n := range govetPasses {
		d := n
		if m, ok := govet[n]; ok {
			d = m
		}
		src := filepath.Join(xt, "go/analysis/passes", d, "testdata/src")
		if _, err := os.Stat(src); err != nil {
			continue
		}
		out = append(out, caseDef{Linter: "govet", Name: n, Analyzer: n, Src: src, Gopath: true})
	}
	flat := map[string]bool{"asciicheck": true, "ineffassign": true, "unconvert": true, "errcheck": true}
	out = append(out, caseDef{Linter: "unused", Name: "unused", Analyzer: "unused", Src: filepath.Join(hs, "unused/testdata/src/example.com"), Gopath: true, GoVer: *goVer})
	up := modDir("mvdan.cc/unparam", "v0.0.0-20260823230713-2fa3d841b0c8")
	scripts, _ := filepath.Glob(filepath.Join(up, "testdata/script/*.txtar"))
	for _, sc := range scripts {
		b, _ := os.ReadFile(sc)
		if strings.Contains(string(b), "-tests") || strings.Contains(string(b), "-badflag") || strings.Contains(string(b), "unparam -h") {
			continue
		}
		out = append(out, caseDef{Linter: "unparam", Name: strings.TrimSuffix(filepath.Base(sc), ".txtar"), Analyzer: "unparam", Script: sc, GoVer: *goVer})
	}
	out = append(out, glDiscover()...)
	hosted := []struct{ l, mod, ver, sub string }{
		{"asciicheck", "github.com/golangci/asciicheck", "v0.5.0", "testdata"},
		{"bodyclose", "github.com/timakin/bodyclose", "v0.0.0-20260723120731-857993a2939c", "passes/bodyclose/testdata/src"},
		{"containedctx", "github.com/sivchari/containedctx", "v1.0.3", "testdata/src"},
		{"durationcheck", "github.com/charithe/durationcheck", "v0.0.11", "testdata/src"},
		{"errname", "github.com/Antonboom/errname", "v1.1.2", "pkg/analyzer/testdata/src"},
		{"gochecksumtype", "github.com/alecthomas/go-check-sumtype", "v0.5.1-0.20260828200218-ae6904d28606", "testdata/src"},
		{"goprintffuncname", "github.com/golangci/go-printf-func-name", "v0.1.1", "testdata/src"},
		{"ineffassign", "github.com/gordonklaus/ineffassign", "v0.2.0", "pkg/ineffassign/testdata"},
		{"nilerr", "github.com/gostaticanalysis/nilerr", "v0.1.2", "testdata/src"},
		{"nosprintfhostport", "github.com/stbenjam/no-sprintf-host-port", "v0.3.1", "testdata/src"},
		{"unconvert", "github.com/golangci/unconvert", "v0.0.0-20250410112200-a129a6e6413e", "testdata"},
		{"errcheck", "github.com/kisielk/errcheck", "v1.30.0", "testdata"},
		{"wastedassign", "github.com/sanposhiho/wastedassign/v2", "v2.1.0", "testdata/src"},
		{"cyclop", "github.com/bkielbasa/cyclop", "v1.2.3", "testdata/src"},
		{"interfacebloat", "github.com/sashamelentyev/interfacebloat", "v1.1.0", "pkg/analyzer/testdata/src"},
	}
	out = append(out, caseDef{Linter: "errcheck", Name: "errcheck/src", Analyzer: "errcheck", Src: filepath.Join(modDir("github.com/kisielk/errcheck", "v1.30.0"), "errcheck/testdata/src"), Gopath: true, GoVer: *goVer, AnyMsg: true})
	for _, h := range hosted {
		src := filepath.Join(modDir(h.mod, h.ver), h.sub)
		if _, err := os.Stat(src); err != nil {
			out = append(out, caseDef{Linter: h.l, Name: h.l + " (no testdata at " + h.sub + ")", Src: ""})
			continue
		}
		out = append(out, caseDef{Linter: h.l, Name: h.l, Analyzer: h.l, Src: src, Gopath: !flat[h.l], GoVer: *goVer})
	}
	return out
}

var govetPasses = []string{
	"appends", "asmdecl", "assign", "atomic", "atomicalign", "bools", "buildtag", "cgocall", "composites", "copylocks",
	"deepequalerrors", "defers", "directive", "errorsas", "fieldalignment", "findcall", "framepointer", "hostport",
	"httpmux", "httpresponse", "ifaceassert", "inline", "loopclosure", "lostcancel", "nilfunc", "nilness",
	"printf", "reflectvaluecompare", "shadow", "shift", "sigchanyzer", "slog", "sortslice", "stdmethods", "stdversion",
	"stringintconv", "structtag", "testinggoroutine", "tests", "timeformat", "unmarshal", "unreachable", "unsafeptr",
	"unusedresult", "unusedwrite", "waitgroup",
}

func run(c caseDef) result {
	r := result{Case: c.Linter + ":" + c.Name, Linter: c.Linter}
	if c.GLFile != "" {
		return runGL(c)
	}
	if c.Src == "" && c.Script == "" {
		r.Err = "no testdata"
		return r
	}
	dir := filepath.Join(*work, "cases", strings.ReplaceAll(c.Linter+"_"+c.Name, "/", "_"))
	os.RemoveAll(dir)
	var golden []note
	if c.Script != "" {
		g, err := extractTxtar(c.Script, dir)
		if err != nil {
			r.Err = err.Error()
			return r
		}
		golden = g
	} else if err := copyTree(c.Src, dir); err != nil {
		r.Err = err.Error()
		return r
	}
	gv := c.GoVer
	if c.Gopath {
		gv = *goVer
		if c.Analyzer == "loopclosure" {
			gv = "1.21"
		}
		rewriteImports(dir)
	}
	if c.Script == "" {
		_ = os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.com\n\ngo "+gv+"\n"), 0o644)
		os.Remove(filepath.Join(dir, "go.sum"))
	}
	addStubs(c, dir, gv)
	notes := append(collectNotes(dir), golden...)
	if c.AnyMsg {
		for i := range notes {
			notes[i].match = func(string) bool { return true }
		}
	}
	args := []string{"lint", "-no-config", "-no-cache", "-uniq-by-line=false", "-rules", "none", "-typed", c.Analyzer, "-format", "json"}
	if *extra != "" {
		args = append(args, strings.Fields(*extra)...)
	}
	args = append(args, ".")
	var diags []diag
	seen := map[diag]bool{}
	for _, env := range caseEnvs(c) {
		cmd := exec.CommandContext(context.Background(), *vxc, args...)
		cmd.Dir = dir
		cmd.Env = append(append(os.Environ(), "GOFLAGS="+modFlag(dir), "GOPROXY=off", "GOWORK=off", "GO111MODULE=on"), env...)
		var so, se strings.Builder
		cmd.Stdout, cmd.Stderr = &so, &se
		_ = cmd.Run()
		var ds []diag
		txt := so.String()
		if i := strings.Index(txt, "["); i >= 0 {
			if err := json.Unmarshal([]byte(txt[i:]), &ds); err != nil {
				r.Err = "bad json: " + err.Error() + " stderr=" + trunc(se.String())
				return r
			}
		} else if strings.TrimSpace(txt) != "" {
			r.Err = "no json: " + trunc(txt) + trunc(se.String())
			return r
		}
		if len(ds) == 0 && len(notes) > 0 && se.Len() > 0 && !strings.Contains(se.String(), "typed:") {
			r.Err = "stderr: " + trunc(se.String())
		}
		for _, d := range ds {
			if !seen[d] {
				seen[d] = true
				diags = append(diags, d)
			}
		}
	}
	r.Notes = len(notes)
	r.Diags = len(diags)
	byKey := map[string][]*note{}
	for i := range notes {
		n := &notes[i]
		k := n.file + ":" + strconv.Itoa(n.line)
		byKey[k] = append(byKey[k], n)
	}
	for _, d := range diags {
		k := d.File + ":" + strconv.Itoa(d.Line)
		ok := false
		for i, n := range byKey[k] {
			m := strings.ReplaceAll(d.Msg, "example.com/", "")
			if n.match(d.Msg) || n.match(stripPrefix(d.Msg)) || n.match(m) || n.match(stripPrefix(m)) {
				byKey[k] = append(byKey[k][:i], byKey[k][i+1:]...)
				ok = true
				break
			}
		}
		if ok {
			r.Matched++
		} else {
			r.Extra = append(r.Extra, fmt.Sprintf("%s:%d:%d [%s] %s", d.File, d.Line, d.Col, d.Rule, strings.ReplaceAll(d.Msg, "\n", " ")))
		}
	}
	for k, ns := range byKey {
		for _, n := range ns {
			r.Missing = append(r.Missing, fmt.Sprintf("%s want %s", k, n.raw))
		}
	}
	if *peer {
		peerRun(c, dir, diags, &r)
	}
	sort.Strings(r.Extra)
	sort.Strings(r.Missing)
	return r
}

var stubs = map[string][2]string{
	"SA5008": {"github.com/jessevdk/go-flags", "package flags\n"},
	"SA1019": {"github.com/golang/protobuf/proto", "// Deprecated: Alas, it is deprecated.\npackage proto\n"},
}

func addStubs(c caseDef, dir, gv string) {
	st, ok := stubs[c.Analyzer]
	if !ok {
		return
	}
	d := filepath.Join(dir, "vendor", st[0])
	_ = os.MkdirAll(d, 0o755)
	_ = os.WriteFile(filepath.Join(d, "stub.go"), []byte(st[1]), 0o644)
	_ = os.WriteFile(filepath.Join(dir, "vendor", "modules.txt"), []byte("# "+st[0]+" v0.0.0\n## explicit\n"+st[0]+"\n"), 0o644)
	_ = os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.com\n\ngo "+gv+"\n\nrequire "+st[0]+" v0.0.0\n"), 0o644)
}

var goldenRE = regexp.MustCompile(`^(.+?):(\d+):(\d+): (.*)$`)

func extractTxtar(path, dir string) ([]note, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var notes []note
	name := ""
	var buf []string
	flush := func() error {
		if name == "" {
			return nil
		}
		body := strings.Join(buf, "\n")
		if name == "stdout.golden" {
			for _, l := range buf {
				if m := goldenRE.FindStringSubmatch(l); m != nil {
					ln, _ := strconv.Atoi(m[2])
					msg := strings.NewReplacer("`", "").Replace(m[4])
					notes = append(notes, note{file: m[1], line: ln, raw: l, match: func(x string) bool { return strings.NewReplacer("`", "").Replace(x) == msg }})
				}
			}
			return nil
		}
		t := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(t), 0o755); err != nil {
			return err
		}
		return os.WriteFile(t, []byte(body+"\n"), 0o644)
	}
	for _, l := range strings.Split(string(b), "\n") {
		if strings.HasPrefix(l, "-- ") && strings.HasSuffix(l, " --") {
			if err := flush(); err != nil {
				return nil, err
			}
			name = strings.TrimSpace(l[3 : len(l)-3])
			buf = nil
			continue
		}
		if name != "" {
			buf = append(buf, l)
		}
	}
	return notes, flush()
}

func modFlag(dir string) string {
	if _, err := os.Stat(filepath.Join(dir, "vendor")); err == nil {
		return "-mod=vendor"
	}
	return "-mod=mod"
}

func caseEnvs(c caseDef) [][]string {
	if c.Analyzer == "SA4032" {
		return [][]string{{"GOOS=linux"}, {"GOOS=windows"}, {"GOOS=plan9"}, {"GOOS=freebsd"}, {"GOOS=darwin"}}
	}
	return [][]string{caseEnv(c)}
}

func caseEnv(c caseDef) []string {
	if c.Analyzer == "SA1027" {
		return []string{"GOARCH=386"}
	}
	if c.Linter == "govet" && c.Analyzer == "atomicalign" {
		return []string{"GOARCH=386"}
	}
	return nil
}

func peerCommand(cfg string) *exec.Cmd {
	args := []string{"golangci-lint", "run", "--config", cfg, "--output.json.path", "stdout", "--output.text.path", "", "--show-stats=false", "./..."}
	if *lock != "" {
		args = append([]string{"flock", *lock}, args...)
	}
	return exec.CommandContext(context.Background(), args[0], args[1:]...)
}

func peerConfig(c caseDef) string {
	switch c.Linter {
	case "govet":
		return "version: \"2\"\nlinters:\n  default: none\n  enable: [govet]\n  settings:\n    govet:\n      disable-all: true\n      enable: [" + c.Analyzer + "]\nissues:\n  max-issues-per-linter: 0\n  max-same-issues: 0\n  uniq-by-line: false\n"
	case "staticcheck":
		return "version: \"2\"\nlinters:\n  default: none\n  enable: [staticcheck]\n  settings:\n    staticcheck:\n      checks: [\"" + c.Analyzer + "\"]\nissues:\n  max-issues-per-linter: 0\n  max-same-issues: 0\n  uniq-by-line: false\n"
	}
	return "version: \"2\"\nlinters:\n  default: none\n  enable: [" + c.Linter + "]\nissues:\n  max-issues-per-linter: 0\n  max-same-issues: 0\n  uniq-by-line: false\n"
}

func peerRun(c caseDef, dir string, diags []diag, r *result) {
	cfg := filepath.Join(dir, ".peer.yml")
	_ = os.WriteFile(cfg, []byte(peerConfig(c)), 0o644)
	cmd := peerCommand(cfg)
	cmd.Dir = dir
	cmd.Env = append(append(os.Environ(), "GOFLAGS="+modFlag(dir), "GOPROXY=off", "GOWORK=off", "GO111MODULE=on", "GOLANGCI_LINT_CACHE="+filepath.Join(*work, "glcache")), caseEnv(c)...)
	var so, se strings.Builder
	cmd.Stdout, cmd.Stderr = &so, &se
	_ = cmd.Run()
	peerDiff(so.String(), se.String(), diags, r)
}

func peerDiff(txt, serr string, diags []diag, r *result) {
	var out struct {
		Issues []struct {
			FromLinter string
			Text       string
			Pos        struct {
				Filename string
				Line     int
				Column   int
			}
		}
	}
	if i := strings.Index(txt, "{"); i >= 0 {
		if err := json.Unmarshal([]byte(txt[i:]), &out); err != nil {
			r.PeerErr = "bad json " + err.Error() + trunc(serr)
			return
		}
	} else {
		r.PeerErr = "no json: " + trunc(txt) + trunc(serr)
		return
	}
	norm := func(m string) string { return strings.ReplaceAll(strings.ReplaceAll(m, "\n", " "), "example.com/", "") }
	vx := map[string]int{}
	for _, d := range diags {
		vx[fmt.Sprintf("%s:%d:%d %s", d.File, d.Line, d.Col, norm(d.Msg))]++
	}
	pe := map[string]int{}
	for _, i := range out.Issues {
		f := strings.TrimPrefix(i.Pos.Filename, "./")
		m := i.Text
		pe[fmt.Sprintf("%s:%d:%d %s", f, i.Pos.Line, i.Pos.Column, norm(m))]++
	}
	for k, n := range vx {
		if pe[k] < n {
			r.VxOnly = append(r.VxOnly, k)
		}
	}
	for k, n := range pe {
		if vx[k] < n {
			r.PeerOnly = append(r.PeerOnly, k)
		}
	}
	sort.Strings(r.VxOnly)
	sort.Strings(r.PeerOnly)
}

func runGL(c caseDef) result {
	r := result{Case: c.Linter + ":" + c.Name, Linter: c.Linter}
	dir := filepath.Join(*work, "cases", "gl_"+strings.TrimSuffix(c.Name, ".go")+"_"+strings.TrimPrefix(c.Linter, "gl:"))
	os.RemoveAll(dir)
	if _, err := glSetup(c, dir); err != nil {
		r.Err = err.Error()
		return r
	}
	notes := collectNotes(dir)
	args := []string{"lint", "-no-cache", "-format", "json", "."}
	cmd := exec.CommandContext(context.Background(), *vxc, args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOFLAGS=-mod=mod", "GOPROXY=off", "GOWORK=off", "GO111MODULE=on")
	var so, se strings.Builder
	cmd.Stdout, cmd.Stderr = &so, &se
	_ = cmd.Run()
	var diags []diag
	txt := so.String()
	if i := strings.Index(txt, "["); i >= 0 {
		if err := json.Unmarshal([]byte(txt[i:]), &diags); err != nil {
			r.Err = "bad json: " + err.Error() + " stderr=" + trunc(se.String())
			return r
		}
	} else if strings.TrimSpace(txt) != "" {
		r.Err = "no json: " + trunc(txt) + trunc(se.String())
		return r
	}
	if len(diags) == 0 && len(notes) > 0 && se.Len() > 0 && !strings.Contains(se.String(), "typed:") {
		r.Err = "stderr: " + trunc(se.String())
	}
	compare(&r, notes, diags)
	if *peer {
		peerRunCfg(dir, diags, &r)
	}
	sort.Strings(r.Extra)
	sort.Strings(r.Missing)
	return r
}

func compare(r *result, notes []note, diags []diag) {
	r.Notes = len(notes)
	r.Diags = len(diags)
	byKey := map[string][]*note{}
	for i := range notes {
		n := &notes[i]
		k := n.file + ":" + strconv.Itoa(n.line)
		byKey[k] = append(byKey[k], n)
	}
	for _, d := range diags {
		k := d.File + ":" + strconv.Itoa(d.Line)
		ok := false
		for i, n := range byKey[k] {
			m := strings.ReplaceAll(d.Msg, "example.com/", "")
			if n.match(d.Msg) || n.match(stripPrefix(d.Msg)) || n.match(m) || n.match(stripPrefix(m)) {
				byKey[k] = append(byKey[k][:i], byKey[k][i+1:]...)
				ok = true
				break
			}
		}
		if ok {
			r.Matched++
		} else {
			r.Extra = append(r.Extra, fmt.Sprintf("%s:%d:%d [%s] %s", d.File, d.Line, d.Col, d.Rule, strings.ReplaceAll(d.Msg, "\n", " ")))
		}
	}
	for k, ns := range byKey {
		for _, n := range ns {
			r.Missing = append(r.Missing, fmt.Sprintf("%s want %s", k, n.raw))
		}
	}
}

func peerRunCfg(dir string, diags []diag, r *result) {
	cmd := peerCommand(filepath.Join(dir, ".golangci.yml"))
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOFLAGS=-mod=mod", "GOPROXY=off", "GOWORK=off", "GO111MODULE=on", "GOLANGCI_LINT_CACHE="+filepath.Join(*work, "glcache"))
	var so, se strings.Builder
	cmd.Stdout, cmd.Stderr = &so, &se
	_ = cmd.Run()
	peerDiff(so.String(), se.String(), diags, r)
}

func trunc(s string) string {
	s = strings.TrimSpace(s)
	if len(s) > 300 {
		s = s[:300]
	}
	return strings.ReplaceAll(s, "\n", " | ")
}

var prefixRE = regexp.MustCompile(`^[A-Za-z0-9_]+: `)

func stripPrefix(m string) string { return prefixRE.ReplaceAllString(m, "") }

func copyTree(src, dst string) error {
	return filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(src, p)
		t := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(t, 0o755)
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		return os.WriteFile(t, b, 0o644)
	})
}

var importLine = regexp.MustCompile(`(?m)^(\s*(?:import\s+)?(?:[A-Za-z_.][A-Za-z0-9_]*\s+)?)"([^"\n]+)"`)

func rewriteImports(root string) {
	pk := map[string]bool{}
	_ = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && strings.HasSuffix(p, ".go") {
			rel, _ := filepath.Rel(root, filepath.Dir(p))
			pk[filepath.ToSlash(rel)] = true
		}
		return nil
	})
	_ = filepath.WalkDir(root, func(p string, d fs.DirEntry, _ error) error {
		if d == nil || d.IsDir() || !strings.HasSuffix(p, ".go") {
			return nil
		}
		b, _ := os.ReadFile(p)
		out := importLine.ReplaceAllStringFunc(string(b), func(m string) string {
			sm := importLine.FindStringSubmatch(m)
			if pk[sm[2]] && sm[2] != "." {
				return sm[1] + `"example.com/` + sm[2] + `"`
			}
			return m
		})
		if out != string(b) {
			_ = os.WriteFile(p, []byte(out), 0o644)
		}
		return nil
	})
}

func collectNotes(root string) []note {
	var out []note
	_ = filepath.WalkDir(root, func(p string, d fs.DirEntry, _ error) error {
		if d == nil || d.IsDir() || !strings.HasSuffix(p, ".go") {
			return nil
		}
		rel, _ := filepath.Rel(root, p)
		b, _ := os.ReadFile(p)
		fset := token.NewFileSet()
		f := fset.AddFile(p, -1, len(b))
		var s gscan.Scanner
		s.Init(f, b, nil, gscan.ScanComments)
		for {
			pos, tok, lit := s.Scan()
			if tok == token.EOF {
				break
			}
			if tok != token.COMMENT {
				continue
			}
			line := fset.Position(pos).Line
			out = append(out, parseComment(filepath.ToSlash(rel), line, lit)...)
		}
		return nil
	})
	return out
}

func parseComment(file string, line int, lit string) []note {
	if i := strings.Index(lit, "//@"); i >= 0 {
		return parseAt(file, line, lit[i+3:])
	}
	if strings.HasPrefix(lit, "/*@") {
		return parseAt(file, line, lit[3:])
	}
	text := lit
	if strings.HasPrefix(text, "//") {
		text = text[2:]
	} else {
		text = strings.TrimSuffix(strings.TrimPrefix(text, "/*"), "*/")
	}
	if t := strings.TrimSpace(text); t == "UNCHECKED" {
		return []note{{file: file, line: line, raw: t, match: func(m string) bool { return strings.Contains(m, "Error return value") }}}
	}
	var rest string
	if i := strings.Index(text, "// want "); i >= 0 {
		rest = text[i+8:]
	} else if i := strings.Index(text, "/* want "); i >= 0 {
		rest = text[i+8:]
	} else if strings.HasPrefix(strings.TrimSpace(text), "want ") {
		rest = strings.TrimSpace(text)[5:]
	} else {
		return nil
	}
	return parseWant(file, line, rest)
}

func parseWant(file string, line int, text string) []note {
	var sc tscan.Scanner
	sc.Init(strings.NewReader(text))
	sc.Error = func(*tscan.Scanner, string) {}
	sc.Mode = tscan.ScanIdents | tscan.ScanStrings | tscan.ScanRawStrings | tscan.ScanInts
	delta := 0
	var out []note
	for {
		tok := sc.Scan()
		switch tok {
		case '+':
			sc.Scan()
			delta, _ = strconv.Atoi(sc.TokenText())
		case tscan.String, tscan.RawString:
			pat, err := strconv.Unquote(sc.TokenText())
			if err != nil {
				continue
			}
			re, err := regexp.Compile(pat)
			if err != nil {
				continue
			}
			out = append(out, note{file: file, raw: sc.TokenText(), match: re.MatchString})
		case tscan.Ident:
			sc.Scan()
			sc.Scan()
		case tscan.EOF:
			for i := range out {
				out[i].line = line + delta
			}
			return out
		default:
		}
	}
}

var diagRE = regexp.MustCompile(`diag\s*\(`)

var usedRE = regexp.MustCompile(`used\("([^"]+)",\s*false\)`)

func parseAt(file string, line int, text string) []note {
	var out []note
	if strings.Contains(text, "used(") || strings.Contains(text, "used_test(") {
		for _, m := range usedRE.FindAllStringSubmatch(text, -1) {
			name := m[1]
			re := regexp.MustCompile(`\b` + regexp.QuoteMeta(name) + ` is unused`)
			out = append(out, note{file: file, line: line, raw: "unused " + name, match: re.MatchString})
		}
		return out
	}
	if !diagRE.MatchString(text) && !strings.Contains(text, "(") {
		t := strings.TrimSpace(text)
		if t == "" {
			return nil
		}
		return []note{{file: file, line: line, raw: t, match: func(m string) bool { return strings.Contains(m, t) }}}
	}
	for {
		loc := diagRE.FindStringIndex(text)
		i := -1
		if loc != nil {
			i = loc[0]
		}
		if i < 0 {
			return out
		}
		text = text[loc[1]:]
		re := false
		t := strings.TrimLeft(text, " ")
		if strings.HasPrefix(t, "re") {
			re = true
			t = t[2:]
		}
		if t == "" || (t[0] != '"' && t[0] != '`') {
			continue
		}
		end := -1
		if t[0] == '`' {
			if j := strings.Index(t[1:], "`"); j >= 0 {
				end = j + 2
			}
		} else {
			for j := 1; j < len(t); j++ {
				if t[j] == '\\' {
					j++
				} else if t[j] == '"' {
					end = j + 1
					break
				}
			}
		}
		if end < 0 {
			return out
		}
		lit := t[:end]
		text = t[end:]
		s, err := strconv.Unquote(lit)
		if err != nil {
			continue
		}
		n := note{file: file, line: line, raw: lit}
		if re {
			rx, err := regexp.Compile(s)
			if err != nil {
				continue
			}
			n.match = rx.MatchString
		} else {
			n.match = func(m string) bool { return strings.Contains(m, s) }
		}
		out = append(out, n)
	}
}

func report(rs []result) {
	type agg struct{ cases, equal, errs, notes, matched, extra, missing int }
	by := map[string]*agg{}
	var names []string
	for _, r := range rs {
		a := by[r.Linter]
		if a == nil {
			a = &agg{}
			by[r.Linter] = a
			names = append(names, r.Linter)
		}
		a.cases++
		a.notes += r.Notes
		a.matched += r.Matched
		a.extra += len(r.Extra)
		a.missing += len(r.Missing)
		switch {
		case r.Err != "":
			a.errs++
		case len(r.Extra) == 0 && len(r.Missing) == 0:
			a.equal++
		}
		if *verb || r.Err != "" || len(r.Extra) > 0 || len(r.Missing) > 0 {
			if r.Err != "" {
				fmt.Printf("ERR  %s: %s\n", r.Case, r.Err)
			}
			for _, e := range r.Extra {
				fmt.Printf("EXTRA   %s | %s\n", r.Case, e)
			}
			for _, e := range r.Missing {
				fmt.Printf("MISSING %s | %s\n", r.Case, e)
			}
			for _, e := range r.VxOnly {
				fmt.Printf("VXONLY  %s | %s\n", r.Case, e)
			}
			for _, e := range r.PeerOnly {
				fmt.Printf("PEERONLY %s | %s\n", r.Case, e)
			}
			if r.PeerErr != "" {
				fmt.Printf("PEERERR %s | %s\n", r.Case, r.PeerErr)
			}
		}
	}
	sort.Strings(names)
	fmt.Println("== summary: linter cases equal err notes matched extra missing")
	for _, n := range names {
		a := by[n]
		fmt.Printf("SUM %-18s %4d %4d %3d %5d %5d %4d %4d\n", n, a.cases, a.equal, a.errs, a.notes, a.matched, a.extra, a.missing)
	}
}
