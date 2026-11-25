// Command fmtgolden runs the golden cases the formatters ship through vxfmt and compares the bytes.
// The cases are read at run time from the toolchain and the module cache, never copied.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"golang.org/x/tools/txtar"
)

var pinGolines = "github.com/golangci/golines@v0.16.1"

const (
	pinGofumpt = "mvdan.cc/gofumpt@v0.12.0"
	pinTools   = "golang.org/x/tools@v0.53.0"
	pinGci     = "github.com/daixiang0/gci@v0.14.0"
)

type kase struct {
	peer, id string
	files    map[string][]byte
	target   string
	want     []byte
	config   string
	stdin    bool
	env      []string
	oracle   []string
}

type result struct {
	kase
	got    []byte
	exit   int
	stderr string
	equal  bool
}

func main() {
	vxfmt := flag.String("vxfmt", "vxfmt", "vxfmt binary")
	goroot := flag.String("goroot", "", "GOROOT holding the pinned gofmt testdata (default: go env GOROOT)")
	modcache := flag.String("modcache", "", "module cache holding the pinned sources (default: go env GOMODCACHE)")
	divergences := flag.String("divergences", "", "DIVERGENCES.md whose golden entries are accepted")
	only := flag.String("peer", "", "run one peer: gofmt, gofumpt, goimports, gci")
	verbose := flag.Bool("v", false, "print every differing case with its first difference")
	list := flag.Bool("list", false, "print the case ids without running them")
	flag.StringVar(&pinGolines, "golines", pinGolines, "golines module path and version in the module cache")
	jobs := flag.Int("j", 4, "parallel runs")
	flag.Parse()
	if *goroot == "" {
		*goroot = goEnv("GOROOT")
	}
	if *modcache == "" {
		*modcache = goEnv("GOMODCACHE")
	}
	v, err := os.ReadFile(filepath.Join(*goroot, "VERSION"))
	if err != nil {
		fmt.Fprintln(os.Stderr, "fmtgolden:", err)
		os.Exit(2)
	}
	fmt.Printf("toolchain %s, golden cases read from %s\n", firstLine(v), *goroot)
	var cases []kase
	var errs []string
	for _, c := range []struct {
		peer string
		load func(string, string) ([]kase, error)
	}{{"gofmt", loadGofmt}, {"gofumpt", loadGofumpt}, {"goimports", loadGoimports}, {"gci", loadGci}, {"golines", loadGolines}} {
		if *only != "" && *only != c.peer {
			continue
		}
		ks, err := c.load(*goroot, *modcache)
		if err != nil {
			errs = append(errs, c.peer+": "+err.Error())
		}
		cases = append(cases, ks...)
	}
	if len(errs) > 0 {
		fmt.Fprintln(os.Stderr, "fmtgolden:", strings.Join(errs, "; "))
		os.Exit(2)
	}
	if *list {
		for _, c := range cases {
			fmt.Println(c.peer + "/" + c.id)
		}
		return
	}
	if strings.Contains(*vxfmt, "/") {
		abs, err := filepath.Abs(*vxfmt)
		if err != nil {
			fmt.Fprintln(os.Stderr, "fmtgolden:", err)
			os.Exit(2)
		}
		*vxfmt = abs
	}
	accepted := acceptedIDs(*divergences)
	results := runAll(cases, *vxfmt, *jobs)
	os.Exit(report(results, accepted, *verbose))
}

func goEnv(name string) string {
	out, err := exec.CommandContext(context.Background(), "go", "env", name).Output()
	if err != nil {
		fmt.Fprintln(os.Stderr, "fmtgolden: go env", name, err)
		os.Exit(2)
	}
	return strings.TrimSpace(string(out))
}

func firstLine(b []byte) string {
	s, _, _ := strings.Cut(string(b), "\n")
	return s
}

func read(path string) ([]byte, error) { return os.ReadFile(path) }

var gofmtFlag = regexp.MustCompile(`(?m)^[ \t]*//gofmt(?: (.*))?$`)

func loadGofmt(goroot, _ string) ([]kase, error) {
	var out []kase
	dirs := []string{filepath.Join(goroot, "src/cmd/gofmt/testdata"), filepath.Join(goroot, "src/go/printer/testdata")}
	for di, dir := range dirs {
		ins, _ := filepath.Glob(filepath.Join(dir, "*.input"))
		for _, in := range ins {
			base := strings.TrimSuffix(filepath.Base(in), ".input")
			golden := strings.TrimSuffix(in, ".input") + ".golden"
			src, err := read(in)
			if err != nil {
				return nil, err
			}
			want, err := read(golden)
			if err != nil {
				continue
			}
			prefix := "cmd/"
			if di == 1 {
				prefix = "printer/"
			}
			flags := ""
			if m := gofmtFlag.FindSubmatch(src[:min(len(src), 600)]); m != nil {
				flags = strings.TrimSpace(string(m[1]))
			}
			if di == 1 && !printerPlain[base] {
				continue
			}
			cfg, skip := gofmtConfig(flags)
			if skip != "" {
				continue
			}
			stdin := strings.Contains(" "+flags+" ", " -stdin ")
			if di == 1 {
				out = append(out, kase{peer: "gofmt", id: prefix + base, files: map[string][]byte{"a.go": src}, target: "a.go", config: cfg, oracle: []string{filepath.Join(goroot, "bin/gofmt")}})
				continue
			}
			out = append(out, kase{peer: "gofmt", id: prefix + base, files: map[string][]byte{"a.go": src}, target: "a.go", want: want, config: cfg, stdin: stdin})
			out = append(out, kase{peer: "gofmt", id: prefix + base + "#idempotent", files: map[string][]byte{"a.go": want}, target: "a.go", want: want, config: cfg, stdin: stdin})
		}
	}
	return out, nil
}

var printerPlain = map[string]bool{"empty": true, "comments": true, "comments2": true, "alignment": true, "linebreaks": true, "expressions": true, "declarations": true, "statements": true, "slow": true, "go2numbers": true, "generics": true,
	"gobuild1": true, "gobuild2": true, "gobuild3": true, "gobuild4": true, "gobuild5": true, "gobuild6": true, "gobuild7": true}

func gofmtConfig(flags string) (string, string) {
	simplify := false
	var rules [][2]string
	for _, f := range strings.Fields(flags) {
		switch {
		case f == "-s":
			simplify = true
		case f == "-stdin":
		case strings.HasPrefix(f, "-r="):
			p, r, ok := strings.Cut(strings.TrimPrefix(f, "-r="), "->")
			if !ok {
				return "", "bad rule"
			}
			rules = append(rules, [2]string{p, r})
		default:
			return "", "flag " + f
		}
	}
	var b strings.Builder
	fmt.Fprintf(&b, "enable: [gofmt]\nsettings:\n  gofmt:\n    simplify: %t\n", simplify)
	if len(rules) > 0 {
		b.WriteString("    rewrite-rules:\n")
		for _, r := range rules {
			fmt.Fprintf(&b, "      - pattern: %s\n        replacement: %s\n", strconv.Quote(r[0]), strconv.Quote(r[1]))
		}
	}
	return b.String(), ""
}

var execGofumpt = regexp.MustCompile(`(?m)^exec gofumpt ([^\n]*)$`)

func loadGofumpt(_, modcache string) ([]kase, error) {
	dir := filepath.Join(modcache, pinGofumpt, "testdata/script")
	scripts, err := filepath.Glob(filepath.Join(dir, "*.txtar"))
	if err != nil || len(scripts) == 0 {
		return nil, fmt.Errorf("no gofumpt scripts under %s", dir)
	}
	var out []kase
	for _, p := range scripts {
		ar, err := txtar.ParseFile(p)
		if err != nil {
			return nil, err
		}
		files := map[string][]byte{}
		for _, f := range ar.Files {
			files[f.Name] = f.Data
		}
		script := string(ar.Comment)
		name := strings.TrimSuffix(filepath.Base(p), ".txtar")
		env := scriptEnv.FindAllStringSubmatch(script, -1)
		var envs []string
		for _, e := range env {
			envs = append(envs, e[1])
		}
		if m := goModEdit.FindStringSubmatch(script); m != nil {
			files = overlay(files, "go.mod", []byte("module test\n\ngo "+m[1]+"\n"))
		}
		chosen := map[string]string{}
		for _, m := range execGofumpt.FindAllStringSubmatch(script, -1) {
			args := strings.Fields(m[1])
			if slices.Contains(args, "-d") || slices.Contains(args, "-l") {
				continue
			}
			if _, targets, ok := gofumptConfig(args); ok {
				for _, t := range targets {
					chosen[t] = m[1]
				}
			}
		}
		var ts []string
		for t := range chosen {
			ts = append(ts, t)
		}
		sort.Strings(ts)
		for _, t := range ts {
			cfg, _, _ := gofumptConfig(strings.Fields(chosen[t]))
			want, has := files[t+".golden"]
			if _, in := files[t]; !has || !in || bytes.Contains(want, []byte("gofumpt:diagnose")) {
				continue
			}
			id := name + "/" + t
			out = append(out, kase{peer: "gofumpt", id: id, files: files, target: t, want: want, config: cfg, env: envs})
			out = append(out, kase{peer: "gofumpt", id: id + "#idempotent", files: overlay(files, t, want), target: t, want: want, config: cfg, env: envs})
		}
	}
	return out, nil
}

var (
	scriptEnv = regexp.MustCompile(`(?m)^env (GOFUMPT_[A-Z_]+=\S+)$`)
	goModEdit = regexp.MustCompile(`(?m)^exec go mod edit -go=(\S+)$`)
)

func overlay(files map[string][]byte, name string, data []byte) map[string][]byte {
	out := map[string][]byte{}
	for k, v := range files {
		out[k] = v
	}
	out[name] = data
	return out
}

func gofumptConfig(args []string) (string, []string, bool) {
	var targets []string
	simplify := false
	lang := ""
	var extra []string
	for _, a := range args {
		switch {
		case a == "-w" || a == "-d" || a == "-l":
		case a == "-s":
			simplify = true
		case a == "-extra":
			extra = []string{"group-params", "clothe-returns", "balance-calls"}
		case strings.HasPrefix(a, "-extra="):
			v := strings.TrimPrefix(a, "-extra=")
			if v == "false" {
				continue
			}
			for _, e := range strings.Split(v, ",") {
				extra = append(extra, strings.ReplaceAll(e, "_", "-"))
			}
		case strings.HasPrefix(a, "-lang="):
			lang = strings.TrimPrefix(a, "-lang=")
		case strings.HasPrefix(a, "-"):
			return "", nil, false
		case strings.HasSuffix(a, ".go"):
			targets = append(targets, a)
		default:
			return "", nil, false
		}
	}
	var b strings.Builder
	b.WriteString("enable: [gofumpt]\nsettings:\n  gofumpt:\n")
	if lang != "" {
		fmt.Fprintf(&b, "    lang-version: %q\n", lang)
	}
	if len(extra) > 0 {
		b.WriteString("    extra:\n")
		for _, e := range extra {
			fmt.Fprintf(&b, "      %s: true\n", e)
		}
	}
	if simplify {
		b.WriteString("  gofmt:\n    simplify: true\n")
	}
	return b.String(), targets, len(targets) > 0
}

type table struct {
	name, in, out, config string
}

func loadGoimports(_, modcache string) ([]kase, error) {
	dir := filepath.Join(modcache, pinTools, "internal/imports")
	var out []kase
	for _, f := range []string{"fix_test.go", "imports_test.go"} {
		ts, err := tables(filepath.Join(dir, f))
		if err != nil {
			return nil, err
		}
		for _, t := range ts {
			if t.in == "" || t.out == "" {
				continue
			}
			id := strings.TrimSuffix(f, "_test.go") + "/" + t.name
			out = append(out, kase{peer: "goimports", id: id, files: map[string][]byte{"a.go": []byte(t.in)}, target: "a.go", config: "enable: [goimports]\n", oracle: []string{"goimports"}})
		}
	}
	return out, nil
}

func loadGci(_, modcache string) ([]kase, error) {
	path := filepath.Join(modcache, pinGci, "pkg/gci/testdata.go")
	ts, err := tables(path)
	if err != nil {
		return nil, err
	}
	var out []kase
	for _, t := range ts {
		cfg := "enable: [gci]\nsettings:\n  gci:\n" + indent(camelKeys.ReplaceAllStringFunc(t.config, hyphenate), "    ")
		out = append(out, kase{peer: "gci", id: t.name, files: map[string][]byte{"a.go": []byte(t.in)}, target: "a.go", want: []byte(t.out), config: cfg})
	}
	return out, nil
}

var goldenRef = regexp.MustCompile("`(golden/[^`]+)`")

var camelKeys = regexp.MustCompile(`(?m)^[a-z]+(?:[A-Z][a-z]+)+:`)

func hyphenate(k string) string {
	var b strings.Builder
	for _, r := range k {
		if r >= 'A' && r <= 'Z' {
			b.WriteByte('-')
			r += 'a' - 'A'
		}
		b.WriteRune(r)
	}
	return b.String()
}

type golinesConfig struct {
	MaxLen, TabLen                                int
	ShortenComments, ReformatTags, ChainSplitDots bool
}

func loadGolines(_, modcache string) ([]kase, error) {
	root := filepath.Join(modcache, pinGolines, "shorten/testdata")
	var out []kase
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(p, ".go") {
			return err
		}
		src, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		want, err := os.ReadFile(p + ".golden")
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		if err != nil {
			return err
		}
		cfg := golinesConfig{MaxLen: 100, TabLen: 4, ReformatTags: true, ChainSplitDots: true}
		if raw, err := os.ReadFile(strings.TrimSuffix(p, ".go") + ".json"); err == nil {
			cfg = golinesConfig{}
			if err := json.Unmarshal(bytes.ReplaceAll(raw, []byte("{{ .dotFile }}"), nil), &cfg); err != nil {
				return err
			}
		}
		rel, _ := filepath.Rel(root, p)
		y := fmt.Sprintf("enable: [golines]\nsettings:\n  golines:\n    max-len: %d\n    tab-len: %d\n    shorten-comments: %t\n    reformat-tags: %t\n    chain-split-dots: %t\n", cfg.MaxLen, cfg.TabLen, cfg.ShortenComments, cfg.ReformatTags, cfg.ChainSplitDots)
		id := strings.TrimSuffix(rel, ".go")
		out = append(out, kase{peer: "golines", id: id, files: map[string][]byte{"a.go": src}, target: "a.go", want: want, config: y})
		out = append(out, kase{peer: "golines", id: id + "#idempotent", files: map[string][]byte{"a.go": want}, target: "a.go", want: want, config: y})
		return nil
	})
	return out, err
}

func indent(s, p string) string {
	var b strings.Builder
	for _, l := range strings.Split(strings.TrimRight(s, "\n"), "\n") {
		if l != "" {
			b.WriteString(p)
		}
		b.WriteString(l + "\n")
	}
	return b.String()
}

func tables(path string) ([]table, error) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, path, nil, 0)
	if err != nil {
		return nil, err
	}
	consts := map[string]ast.Expr{}
	for _, d := range f.Decls {
		if g, ok := d.(*ast.GenDecl); ok {
			for _, s := range g.Specs {
				if v, ok := s.(*ast.ValueSpec); ok && len(v.Names) == len(v.Values) {
					for i, n := range v.Names {
						consts[n.Name] = v.Values[i]
					}
				}
			}
		}
	}
	var out []table
	seen := map[string]int{}
	ast.Inspect(f, func(n ast.Node) bool {
		cl, ok := n.(*ast.CompositeLit)
		if !ok {
			return true
		}
		var t table
		keyed := false
		var pos []string
		for _, e := range cl.Elts {
			switch e := e.(type) {
			case *ast.KeyValueExpr:
				k, ok := e.Key.(*ast.Ident)
				if !ok {
					return true
				}
				s, ok := eval(e.Value, consts)
				if !ok {
					continue
				}
				keyed = true
				switch k.Name {
				case "name":
					t.name = s
				case "in":
					t.in = s
				case "out":
					t.out = s
				case "config":
					t.config = s
				}
			default:
				s, ok := eval(e, consts)
				if !ok {
					return true
				}
				pos = append(pos, s)
			}
		}
		if !keyed && len(pos) == 4 {
			t = table{name: pos[0], config: pos[1], in: pos[2], out: pos[3]}
		} else if !keyed || t.name == "" {
			return true
		}
		seen[t.name]++
		if seen[t.name] > 1 {
			t.name += "." + strconv.Itoa(seen[t.name])
		}
		out = append(out, t)
		return false
	})
	return out, nil
}

func eval(e ast.Expr, consts map[string]ast.Expr) (string, bool) {
	switch e := e.(type) {
	case *ast.BasicLit:
		if e.Kind != token.STRING {
			return "", false
		}
		s, err := strconv.Unquote(e.Value)
		return s, err == nil
	case *ast.BinaryExpr:
		if e.Op != token.ADD {
			return "", false
		}
		a, ok1 := eval(e.X, consts)
		b, ok2 := eval(e.Y, consts)
		return a + b, ok1 && ok2
	case *ast.ParenExpr:
		return eval(e.X, consts)
	case *ast.Ident:
		if v, ok := consts[e.Name]; ok {
			return eval(v, nil)
		}
	}
	return "", false
}

func runAll(cases []kase, vxfmt string, jobs int) []result {
	res := make([]result, len(cases))
	sem := make(chan struct{}, max(jobs, 1))
	done := make(chan struct{})
	for i := range cases {
		sem <- struct{}{}
		go func() {
			defer func() { <-sem; done <- struct{}{} }()
			res[i] = runOne(cases[i], vxfmt)
		}()
	}
	for range cases {
		<-done
	}
	return res
}

func runOne(c kase, vxfmt string) result {
	r := result{kase: c}
	dir, err := os.MkdirTemp(os.Getenv("TMPDIR"), "fmtgolden")
	if err != nil {
		r.stderr = err.Error()
		r.exit = -1
		return r
	}
	defer os.RemoveAll(dir)
	files := map[string][]byte{}
	for k, v := range c.files {
		files[k] = v
	}
	if _, ok := files["go.mod"]; !ok && c.peer != "gofumpt" {
		files["go.mod"] = []byte("module example.com/m\n\ngo 1.27\n")
	}
	for k, v := range files {
		p := filepath.Join(dir, k)
		if os.MkdirAll(filepath.Dir(p), 0o755) != nil || os.WriteFile(p, v, 0o644) != nil {
			r.exit = -1
			return r
		}
	}
	if err := os.WriteFile(filepath.Join(dir, ".fmtgolden.yml"), []byte(c.config), 0o644); err != nil {
		r.exit = -1
		return r
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	env := append(os.Environ(), "VXFMT_CACHE="+filepath.Join(dir, ".cache"), "XDG_CACHE_HOME="+filepath.Join(dir, ".cache"))
	env = append(env, "GOMODCACHE="+filepath.Join(dir, ".modcache"), "GOFLAGS=-mod=mod", "GOPROXY=off")
	env = append(env, c.env...)
	args := []string{"-no-cache", "-config", ".fmtgolden.yml"}
	if !c.stdin {
		args = append(args, c.target)
	}
	run := func(name string, args ...string) ([]byte, string, int) {
		cmd := exec.CommandContext(ctx, name, args...)
		cmd.Dir = dir
		cmd.Env = env
		if c.stdin {
			cmd.Stdin = bytes.NewReader(files[c.target])
		}
		var so, se bytes.Buffer
		cmd.Stdout, cmd.Stderr = &so, &se
		exit := 0
		var ee *exec.ExitError
		if runErr := cmd.Run(); errors.As(runErr, &ee) {
			exit = ee.ExitCode()
		} else if cmd.ProcessState == nil {
			exit = -1
		}
		return so.Bytes(), strings.TrimSpace(se.String()), exit
	}
	r.got, r.stderr, r.exit = run(vxfmt, args...)
	want := c.want
	if len(c.oracle) > 0 {
		w, _, wexit := run(c.oracle[0], append(c.oracle[1:], c.target)...)
		if wexit != 0 {
			r.equal = r.exit != 0
			r.want = nil
			return r
		}
		want = w
		r.want = w
	}
	r.equal = r.exit == 0 && bytes.Equal(r.got, want)
	return r
}

func acceptedIDs(path string) map[string]string {
	out := map[string]string{}
	if path == "" {
		return out
	}
	b, err := os.ReadFile(path)
	if err != nil {
		fmt.Fprintln(os.Stderr, "fmtgolden:", err)
		os.Exit(2)
	}
	section := ""
	for _, l := range strings.Split(string(b), "\n") {
		if h, ok := strings.CutPrefix(l, "## "); ok {
			section = strings.TrimSpace(h)
			continue
		}
		for _, m := range goldenRef.FindAllStringSubmatch(l, -1) {
			out[m[1]] = section
		}
	}
	return out
}

func report(rs []result, accepted map[string]string, verbose bool) int {
	type tally struct{ run, equal, accepted, differ int }
	per := map[string]*tally{}
	var bad []result
	for _, r := range rs {
		t := per[r.peer]
		if t == nil {
			t = &tally{}
			per[r.peer] = t
		}
		t.run++
		key := "golden/" + r.peer + "/" + r.id
		switch {
		case r.equal:
			t.equal++
		case accepted[key] != "":
			t.accepted++
		default:
			t.differ++
			bad = append(bad, r)
		}
	}
	peers := make([]string, 0, len(per))
	for p := range per {
		peers = append(peers, p)
	}
	sort.Strings(peers)
	for _, p := range peers {
		t := per[p]
		fmt.Printf("%-10s run %4d  equal %4d  accepted %3d  differing %3d\n", p, t.run, t.equal, t.accepted, t.differ)
	}
	sort.Slice(bad, func(i, j int) bool { return bad[i].peer+bad[i].id < bad[j].peer+bad[j].id })
	for _, r := range bad {
		fmt.Printf("DIFF golden/%s/%s exit=%d %s\n", r.peer, r.id, r.exit, firstDiff(r))
		if verbose {
			fmt.Printf("  stderr: %s\n", r.stderr)
		}
	}
	if len(bad) > 0 {
		return 1
	}
	return 0
}

func firstDiff(r result) string {
	if r.exit != 0 {
		return "error: " + firstLine([]byte(r.stderr))
	}
	g, w := strings.Split(string(r.got), "\n"), strings.Split(string(r.want), "\n")
	for i := 0; i < max(len(g), len(w)); i++ {
		var a, b string
		if i < len(g) {
			a = g[i]
		}
		if i < len(w) {
			b = w[i]
		}
		if a != b {
			return fmt.Sprintf("line %d: got %q want %q", i+1, a, b)
		}
	}
	return "bytes differ"
}
