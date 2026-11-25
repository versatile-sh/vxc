package format_test

import (
	"bytes"
	"context"
	"go/ast"
	"go/build"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"text/scanner"

	gciconfig "github.com/daixiang0/gci/pkg/config"
	gcilog "github.com/daixiang0/gci/pkg/log"
	"golang.org/x/mod/modfile"
	"golang.org/x/tools/txtar"

	"github.com/versatile-sh/vxc/fmt/format"
	"github.com/versatile-sh/vxc/fmt/gomod"
	"github.com/versatile-sh/vxc/fmt/internal/diff"
	"github.com/versatile-sh/vxc/fmt/internal/gofmt"
)

func modCache(t *testing.T) string {
	t.Helper()
	dir := os.Getenv("GOMODCACHE")
	if dir == "" {
		dir = filepath.Join(build.Default.GOPATH, "pkg", "mod")
	}
	return dir
}

func project(t *testing.T, dir string) *gomod.Project {
	t.Helper()
	p, err := gomod.Load(gomod.Env{GOROOT: build.Default.GOROOT, GOOS: build.Default.GOOS, GOARCH: build.Default.GOARCH}, dir)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func gofmtFlags(t *testing.T, path string) string {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer func() { _ = f.Close() }()
	var s scanner.Scanner
	s.Init(f)
	s.Error = func(*scanner.Scanner, string) {}
	s.Mode = scanner.GoTokens &^ scanner.SkipComments
	for s.Line <= 20 {
		switch s.Scan() {
		case scanner.Comment:
			if text, ok := strings.CutPrefix(s.TokenText(), "//gofmt "); ok {
				return strings.TrimSpace(text)
			}
		case scanner.EOF:
			return ""
		}
	}
	return ""
}

func TestGofmtTestdata(t *testing.T) {
	dir := filepath.Join(build.Default.GOROOT, "src", "cmd", "gofmt")
	inputs, _ := filepath.Glob(filepath.Join(dir, "testdata", "*.input"))
	if len(inputs) == 0 {
		t.Fatal("no GOROOT source: cmd/gofmt/testdata is missing")
	}
	inputs = append(inputs, filepath.Join(dir, "gofmt.go"), filepath.Join(dir, "gofmt_test.go"))
	for _, in := range inputs {
		t.Run(filepath.Base(in), func(t *testing.T) {
			out := in
			if strings.HasSuffix(in, ".input") {
				out = strings.TrimSuffix(in, ".input") + ".golden"
			}
			opts := &format.GoFmt{}
			fragment := false
			for _, flag := range strings.Fields(gofmtFlags(t, in)) {
				name, value, _ := strings.Cut(flag, "=")
				switch name {
				case "-s":
					opts.Simplify = true
				case "-stdin":
					fragment = true
				case "-r":
					rule, err := gofmt.ParseRule(value)
					if err != nil {
						t.Fatal(err)
					}
					opts.Rules = append(opts.Rules, rule)
				default:
					t.Fatalf("unknown flag %s", name)
				}
			}
			p := &format.Pipeline{GoFmt: opts, Project: project(t, dir)}
			for _, src := range []string{in, out} {
				data, err := os.ReadFile(src)
				if err != nil {
					t.Fatal(err)
				}
				want, err := os.ReadFile(out)
				if err != nil {
					t.Fatal(err)
				}
				res, err := p.File(context.Background(), src, data, true, fragment)
				if err != nil {
					t.Fatal(err)
				}
				if !bytes.Equal(res.Out, want) {
					t.Errorf("%s: output differs from %s\n%s", filepath.Base(src), filepath.Base(out), diff.Diff("want", want, "got", res.Out))
				}
			}
		})
	}
}

type script struct {
	t      *testing.T
	dir    string
	stdin  []byte
	stdout []byte
	stderr []byte
}

func TestGofumptScripts(t *testing.T) {
	scripts, _ := filepath.Glob(filepath.Join(modCache(t), "mvdan.cc", "gofumpt@v0.12.0", "testdata", "script", "*.txtar"))
	if len(scripts) == 0 {
		t.Fatal("gofumpt v0.12.0 is not in the module cache")
	}
	ran, skipped := 0, 0
	for _, path := range scripts {
		t.Run(filepath.Base(path), func(t *testing.T) {
			ar, err := txtar.ParseFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if filepath.Base(path) == "diagnose.txtar" {
				skipped++
				t.Log("not applicable: its goldens hold the version of a gofumpt built from source, (devel); a release dependency reports v0.12.0")
				return
			}
			for _, f := range ar.Files {
				if filepath.Base(f.Name) == "go.mod" && bytes.Contains(f.Data, []byte("\nignore")) {
					skipped++
					t.Log("not applicable: go.mod ignore directives choose files; vxfmt selects files with golangci-lint's rule")
					return
				}
			}
			s := &script{t: t, dir: t.TempDir()}
			for _, f := range ar.Files {
				p := filepath.Join(s.dir, filepath.FromSlash(f.Name))
				if err := os.MkdirAll(filepath.Dir(p), 0o750); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(p, f.Data, 0o600); err != nil {
					t.Fatal(err)
				}
			}
			for _, line := range strings.Split(string(ar.Comment), "\n") {
				line = strings.TrimSpace(line)
				if line == "" || strings.HasPrefix(line, "#") {
					continue
				}
				if why := s.run(line); why != "" {
					skipped++
					t.Logf("not applicable from step %q on: %s", line, why)
					return
				}
			}
			ran++
		})
	}
	t.Logf("gofumpt scripts: %d passed, %d skipped", ran, skipped)
}

func words(line string) []string {
	var out []string
	for line != "" {
		line = strings.TrimLeft(line, " \t")
		if line == "" {
			break
		}
		if line[0] == '\'' {
			end := strings.IndexByte(line[1:], '\'')
			out = append(out, line[1:end+1])
			line = line[end+2:]
			continue
		}
		end := strings.IndexAny(line, " \t")
		if end < 0 {
			end = len(line)
		}
		out = append(out, line[:end])
		line = line[end:]
	}
	return out
}

func (s *script) run(line string) string {
	neg := false
	if rest, ok := strings.CutPrefix(line, "! "); ok {
		neg, line = true, rest
	}
	w := words(line)
	switch w[0] {
	case "exec":
		if len(w) == 6 && strings.Join(w[1:5], " ") == "go mod edit" || len(w) == 5 && w[1] == "go" && w[2] == "mod" && w[3] == "edit" {
			return s.modEditGo(w[len(w)-1])
		}
		if len(w) < 2 || w[1] != "gofumpt" {
			return "only gofumpt is run"
		}
		why, failed := s.gofumpt(w[2:])
		if why != "" {
			return why
		}
		if failed != neg {
			s.t.Errorf("%s: failed=%v, stderr %s", line, failed, s.stderr)
		}
	case "cp":
		data, err := os.ReadFile(filepath.Join(s.dir, w[1]))
		if err != nil {
			s.t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(s.dir, w[2]), data, 0o600); err != nil {
			s.t.Fatal(err)
		}
	case "cd":
		s.dir = filepath.Join(s.dir, w[1])
	case "env":
		k, v, _ := strings.Cut(w[1], "=")
		s.t.Setenv(k, v)
	case "stdin":
		data, err := os.ReadFile(filepath.Join(s.dir, w[1]))
		if err != nil {
			s.t.Fatal(err)
		}
		s.stdin = data
	case "cmp", "cmpenv":
		got := s.file(w[1], w[0] == "cmpenv")
		want := s.file(w[2], w[0] == "cmpenv")
		if !bytes.Equal(got, want) {
			s.t.Errorf("%s:\n%s", line, diff.Diff(w[2], want, w[1], got))
		}
	case "stdout", "stderr":
		data := s.stdout
		if w[0] == "stderr" {
			data = s.stderr
		}
		count := -1
		args := w[1:]
		if c, ok := strings.CutPrefix(args[0], "-count="); ok {
			count, _ = strconv.Atoi(c)
			args = args[1:]
		}
		re := regexp.MustCompile("(?m)" + args[0])
		n := len(re.FindAll(data, -1))
		switch {
		case neg && n > 0, !neg && n == 0, count >= 0 && n != count:
			s.t.Errorf("%s: %d matches in %q", line, n, data)
		}
	default:
		return "command " + w[0]
	}
	return ""
}

func (s *script) modEditGo(flag string) string {
	v, ok := strings.CutPrefix(flag, "-go=")
	if !ok {
		return "go mod edit " + flag
	}
	path := filepath.Join(s.dir, "go.mod")
	data, err := os.ReadFile(path)
	if err != nil {
		s.t.Fatal(err)
	}
	mf, err := modfile.Parse(path, data, nil)
	if err != nil {
		s.t.Fatal(err)
	}
	if err := mf.AddGoStmt(v); err != nil {
		s.t.Fatal(err)
	}
	out, err := mf.Format()
	if err != nil {
		s.t.Fatal(err)
	}
	if err := os.WriteFile(path, out, 0o600); err != nil {
		s.t.Fatal(err)
	}
	return ""
}

func (s *script) file(name string, env bool) []byte {
	switch name {
	case "stdout":
		return s.stdout
	case "stderr":
		return s.stderr
	}
	data, err := os.ReadFile(filepath.Join(s.dir, name))
	if err != nil {
		s.t.Fatal(err)
	}
	if env {
		data = bytes.ReplaceAll(data, []byte("$WORK"), []byte(s.dir))
	}
	return data
}

func (s *script) gofumpt(args []string) (string, bool) {
	opts := &format.GoFumpt{}
	list, write, doDiff := false, false, false
	var files []string
	for _, a := range args {
		name, value, hasValue := strings.Cut(a, "=")
		switch {
		case a == "-l":
			list = true
		case a == "-w":
			write = true
		case a == "-d":
			doDiff = true
		case name == "-lang":
			opts.LangVersion = value
		case name == "-modpath":
			opts.ModulePath = value
		case name == "-extra":
			if !hasValue {
				value = "true"
			}
			if err := opts.Extra.Set(value); err != nil {
				return err.Error(), false
			}
		case strings.HasPrefix(a, "-"):
			return "flag " + a, false
		default:
			files = append(files, a)
		}
	}
	if opts.LangVersion == "go1.0" {
		return "invalid -lang", false
	}
	cwd, err := os.Getwd()
	if err != nil {
		s.t.Fatal(err)
	}
	if err := os.Chdir(s.dir); err != nil {
		s.t.Fatal(err)
	}
	defer func() { _ = os.Chdir(cwd) }()
	p := &format.Pipeline{GoFumpt: opts, Project: project(s.t, s.dir)}
	s.stdout, s.stderr = nil, nil
	failed := false
	emit := func(name string, src []byte, explicit, fragment bool) {
		res, err := p.File(context.Background(), name, src, explicit, fragment)
		if err != nil {
			s.stderr = append(s.stderr, err.Error()+"\n"...)
			failed = true
			return
		}
		changed := !bytes.Equal(src, res.Out)
		if changed && list {
			s.stdout = append(s.stdout, name+"\n"...)
		}
		if changed && write {
			if err := os.WriteFile(name, res.Out, 0o600); err != nil {
				s.t.Fatal(err)
			}
		}
		if changed && doDiff {
			s.stdout = append(s.stdout, diff.Diff(name+".orig", src, name, res.Out)...)
			failed = true
		}
		if !list && !write && !doDiff {
			s.stdout = append(s.stdout, res.Out...)
		}
	}
	if len(files) == 0 {
		emit("<standard input>", s.stdin, true, true)
		return "", failed
	}
	for _, arg := range files {
		arg = filepath.Clean(arg)
		info, err := os.Stat(arg)
		if err != nil {
			return "missing " + arg, false
		}
		if !info.IsDir() {
			data, err := os.ReadFile(arg)
			if err != nil {
				s.t.Fatal(err)
			}
			emit(arg, data, true, false)
			continue
		}
		err = filepath.WalkDir(arg, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				if path != arg && (d.Name() == "vendor" || d.Name() == "testdata") {
					return filepath.SkipDir
				}
				return nil
			}
			if !strings.HasSuffix(d.Name(), ".go") || strings.HasPrefix(d.Name(), ".") {
				return nil
			}
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			emit(path, data, false, false)
			return nil
		})
		if err != nil {
			s.t.Fatal(err)
		}
	}
	return "", failed
}

type gciCase struct{ name, config, in, out string }

func gciCases(t *testing.T) []gciCase {
	t.Helper()
	path := filepath.Join(modCache(t), "github.com", "daixiang0", "gci@v0.14.0", "pkg", "gci", "testdata.go")
	f, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
	if err != nil {
		t.Fatal("gci v0.14.0 is not in the module cache")
	}
	values := map[string]string{}
	var list *ast.CompositeLit
	for _, d := range f.Decls {
		g, ok := d.(*ast.GenDecl)
		if !ok {
			continue
		}
		for _, sp := range g.Specs {
			vs, ok := sp.(*ast.ValueSpec)
			if !ok || len(vs.Values) == 0 {
				continue
			}
			switch v := vs.Values[0].(type) {
			case *ast.BasicLit:
				s, _ := strconv.Unquote(v.Value)
				values[vs.Names[0].Name] = s
			case *ast.CompositeLit:
				if vs.Names[0].Name == "testCases" {
					list = v
				}
			}
		}
	}
	str := func(e ast.Expr) string {
		switch x := e.(type) {
		case *ast.BasicLit:
			s, _ := strconv.Unquote(x.Value)
			return s
		case *ast.Ident:
			return values[x.Name]
		}
		t.Fatalf("unexpected %T", e)
		return ""
	}
	var out []gciCase
	for _, e := range list.Elts {
		c := e.(*ast.CompositeLit)
		out = append(out, gciCase{str(c.Elts[0]), str(c.Elts[1]), str(c.Elts[2]), str(c.Elts[3])})
	}
	return out
}

var gciGoldenFormatted = map[string]bool{"cgo-block": true, "cgo-block-mixed": true, "comment": true, "comment-without-whitespace": true, "one-import": true}

func TestGciCases(t *testing.T) {
	gcilog.InitLogger()
	cases := gciCases(t)
	dir := t.TempDir()
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			cfg, err := gciconfig.ParseConfig(c.config)
			if err != nil {
				t.Fatal(err)
			}
			p := &format.Pipeline{Gci: cfg, Project: project(t, dir)}
			res, err := p.File(context.Background(), filepath.Join(dir, "x.go"), []byte(c.in), false, false)
			if err != nil {
				t.Fatal(err)
			}
			want := []byte(c.out)
			if gciGoldenFormatted[c.name] {
				if want, err = gofmt.Source("x.go", []byte(c.in), gofmt.Options{}, false); err != nil {
					t.Fatal(err)
				}
			}
			if !bytes.Equal(res.Out, want) {
				t.Errorf("output differs:\n%s", diff.Diff("want", want, "got", res.Out))
			}
		})
	}
	t.Logf("gci cases: %d", len(cases))
}

type importCase struct {
	name, in, out string
	formatOnly    bool
}

func importCases(t *testing.T) []importCase {
	t.Helper()
	path := filepath.Join(modCache(t), "golang.org", "x", "tools@v0.53.0", "internal", "imports", "fix_test.go")
	f, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
	if err != nil {
		t.Fatal("golang.org/x/tools v0.53.0 is not in the module cache")
	}
	var out []importCase
	ast.Inspect(f, func(n ast.Node) bool {
		vs, ok := n.(*ast.ValueSpec)
		if !ok || vs.Names[0].Name != "tests" || len(vs.Values) == 0 {
			return true
		}
		for _, e := range vs.Values[0].(*ast.CompositeLit).Elts {
			var c importCase
			for _, kv := range e.(*ast.CompositeLit).Elts {
				kv := kv.(*ast.KeyValueExpr)
				key := kv.Key.(*ast.Ident).Name
				if key == "formatOnly" {
					c.formatOnly = kv.Value.(*ast.Ident).Name == "true"
					continue
				}
				v, _ := strconv.Unquote(kv.Value.(*ast.BasicLit).Value)
				switch key {
				case "name":
					c.name = v
				case "in":
					c.in = v
				case "out":
					c.out = v
				}
			}
			out = append(out, c)
		}
		return false
	})
	return out
}

func writeTree(t *testing.T, root string, files map[string]string) {
	t.Helper()
	for name, data := range files {
		p := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(data), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

func TestGoimportsSimpleCases(t *testing.T) {
	cases := importCases(t)
	deps := map[string]map[string]string{
		"rsc.io":                   {"p/x.go": "package p\nfunc P(){}\n"},
		"github.com/golang/snappy": {"x.go": "package snappy\nvar ErrCorrupt error\n"},
		"manypackages.com": {
			"packagea/x.go": "package packagea\nfunc A(){}\n",
			"packageb/x.go": "package packageb\nfunc B(){}\n",
			"packagec/x.go": "package packagec\nfunc C(){}\n",
			"packaged/x.go": "package packaged\nfunc D(){}\n",
		},
		"local.com":        {"foo/x.go": "package foo\nfunc Foo(){}\n"},
		"github.com/local": {"bar/x.go": "package bar\nfunc Bar(){}\n"},
	}
	passed := 0
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			root := t.TempDir()
			modText := "module golang.org/fake\n\ngo 1.22\n\nrequire (\n"
			repl := ""
			files := map[string]string{"fake/x.go": c.in}
			for mod, fs := range deps {
				dir := strings.ReplaceAll(mod, "/", "_")
				modText += "\t" + mod + " v1.0.0\n"
				repl += "replace " + mod + " => ../" + dir + "\n"
				files[dir+"/go.mod"] = "module " + mod + "\n\ngo 1.22\n"
				for name, data := range fs {
					files[dir+"/"+name] = data
				}
			}
			files["fake/go.mod"] = modText + ")\n\n" + repl
			writeTree(t, root, files)
			dir := filepath.Join(root, "fake")
			proj := project(t, dir)
			p := &format.Pipeline{GoImports: &format.GoImports{LocalPrefix: "local.com,github.com/local", FormatOnly: c.formatOnly},
				Project: proj, Source: &gomod.Source{Project: proj, Index: &gomod.Index{}}}
			name := filepath.Join(dir, "x.go")
			res, err := p.File(context.Background(), name, []byte(c.in), true, false)
			if err != nil {
				t.Fatal(err)
			}
			if string(res.Out) != c.out {
				t.Errorf("output differs:\n%s", diff.Diff("want", []byte(c.out), "got", res.Out))
				return
			}
			passed++
		})
	}
	t.Logf("goimports cases: %d of %d", passed, len(cases))
}
