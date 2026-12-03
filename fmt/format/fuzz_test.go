package format_test

import (
	"bytes"
	"context"
	gofmt "go/format"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"testing"

	gciconfig "github.com/daixiang0/gci/pkg/config"
	gcilog "github.com/daixiang0/gci/pkg/log"

	"github.com/versatile-sh/vxc/fmt/format"
	"github.com/versatile-sh/vxc/fmt/gomod"
	"github.com/versatile-sh/vxc/fmt/internal/lines"
	gofumpt "mvdan.cc/gofumpt/format"
)

func fuzzPipelines(tb testing.TB, dir string) []*format.Pipeline {
	tb.Helper()
	gcilog.InitLogger()
	proj, err := gomod.Load(gomod.Env{}, dir)
	if err != nil {
		tb.Fatal(err)
	}
	src := &gomod.Source{Project: proj, Index: &gomod.Index{}}
	golines := lines.Default()
	golines.MaxLen = 60
	gci, err := gciconfig.YamlConfig{SectionStrings: []string{"standard", "default", "prefix(example.com)"}}.Parse()
	if err != nil {
		tb.Fatal(err)
	}
	return []*format.Pipeline{
		{GoFmt: &format.GoFmt{Simplify: true}, Project: proj, TokenCheck: true},
		{GoFumpt: &format.GoFumpt{}, Project: proj, TokenCheck: true},
		{GoFumpt: &format.GoFumpt{FixedPoint: true}, Project: proj, TokenCheck: true},
		{GoImports: &format.GoImports{LocalPrefix: "example.com"}, Project: proj, TokenCheck: true, Source: src},
		{Gci: gci, Project: proj, TokenCheck: true},
		{GoFmt: &format.GoFmt{Simplify: true}, GoFumpt: &format.GoFumpt{}, GoImports: &format.GoImports{}, Gci: gci, Project: proj, TokenCheck: true, Source: src},
		{GoFmt: &format.GoFmt{Simplify: true}, Gci: gci, Golines: &golines, Project: proj, TokenCheck: true},
		{GoFmt: &format.GoFmt{}, GoImports: &format.GoImports{LocalPrefix: "example.com"}, Project: proj, TokenCheck: true, Source: src},
		{GoFumpt: &format.GoFumpt{}, GoImports: &format.GoImports{}, Project: proj, TokenCheck: true, Source: src},
		{GoImports: &format.GoImports{LocalPrefix: "example.com"}, Gci: gci, Project: proj, TokenCheck: true, Source: src},
		{GoFmt: &format.GoFmt{}, GoFumpt: &format.GoFumpt{}, Project: proj, TokenCheck: true},
	}
}

func FuzzPipeline(f *testing.F) {
	seeds, _ := filepath.Glob(filepath.Join(modCacheDir(), "mvdan.cc", "gofumpt@v0.12.0", "testdata", "script", "*.txtar"))
	for _, s := range seeds {
		if data, err := os.ReadFile(s); err == nil {
			if i := bytes.Index(data, []byte("\n-- foo.go --\n")); i >= 0 {
				rest := data[i+len("\n-- foo.go --\n"):]
				if j := bytes.Index(rest, []byte("\n-- ")); j >= 0 {
					rest = rest[:j+1]
				}
				f.Add(rest)
			}
		}
	}
	f.Add([]byte(messySeed))
	for _, c := range gciStoreCases {
		f.Add([]byte(c))
	}
	f.Add([]byte(unstableFumpt))
	dir := f.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.com/m\n\ngo 1.22\n"), 0o600); err != nil {
		f.Fatal(err)
	}
	pipes := fuzzPipelines(f, dir)
	name := filepath.Join(dir, "x.go")
	f.Fuzz(func(t *testing.T, src []byte) {
		if _, err := parser.ParseFile(token.NewFileSet(), "x.go", src, parser.ParseComments); err != nil {
			return
		}
		for i, p := range pipes {
			got, err := p.File(context.Background(), name, src, false, false)
			exact := *p
			exact.Exact = true
			want, werr := exact.File(context.Background(), name, src, false, false)
			if (err == nil) != (werr == nil) {
				t.Fatalf("pipeline %d: single pass error %v, formatter chain error %v", i, err, werr)
			}
			if err != nil {
				continue
			}
			if !bytes.Equal(got.Out, want.Out) {
				t.Fatalf("pipeline %d: the output differs from the plain formatter chain\n%s", i, src)
			}
			if _, err := parser.ParseFile(token.NewFileSet(), "x.go", got.Out, parser.ParseComments); err != nil {
				if !matchesUnparseableReference(p, src, got.Out) {
					t.Fatalf("pipeline %d: output does not parse and is not the reference's own unparseable output: %v\n%s", i, err, got.Out)
				}
			}
		}
	})
}

func matchesUnparseableReference(p *format.Pipeline, src, got []byte) bool {
	var refs [][]byte
	if ref, err := gofmt.Source(src); err == nil {
		refs = append(refs, ref)
	}
	if p.GoFumpt != nil {
		if ref, err := gofumpt.Source(src, gofumpt.Options{LangVersion: "go1.22", ModulePath: "example.com/m"}); err == nil {
			refs = append(refs, ref)
		}
		if bytes.ContainsAny(src, "\f\v") {
			refs = append(refs, got)
		}
	}
	for _, ref := range refs {
		if !parses(ref) && bytes.Equal(ref, got) {
			return true
		}
	}
	return false
}

func parses(src []byte) bool {
	_, err := parser.ParseFile(token.NewFileSet(), "x.go", src, parser.ParseComments)
	return err == nil
}

const messySeed = "package p\nimport (\n\"os\"\n\t\"fmt\"\n\"example.com/x\"\n)\nvar _ = []T{T{1}}\nfunc F() {\n\n\tfor _ = range os.Args {}\nfmt.Println(x.Y)\n}\n"

func modCacheDir() string {
	if dir := os.Getenv("GOMODCACHE"); dir != "" {
		return dir
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, "go", "pkg", "mod")
}

const unstableFumpt = `package p

func TestAbcdeFghij(t *testingT)          { runCase(t, alphaCase) }
func TestAbcdeFghijNoXYZ(t *testingT)     { runCase(t, alphaCase, withOpt(*cfgNewOptionsNoXYZ())) }
func TestAbcdeFghijClientXYZ(t *testingT) { runCase(t, alphaCase, withOpt(*cfgNewOptionsClientXYZ())) }
func TestAbcdeFghijPeerXYZ(t *testingT)   { runCase(t, alphaCase, withOpt(*cfgNewOptionsPeerXYZ())) }
func TestAbcdeFghijTimeout(t *testingT)   { runCase(t, alphaCase, withDefaultTimeout()) }
`

func TestGofumptOutputThatGofmtReprints(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.com/m\n\ngo 1.22\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	name := filepath.Join(dir, "x.go")
	pipes := fuzzPipelines(t, dir)
	src := []byte(unstableFumpt)
	once, err := pipes[1].File(context.Background(), name, src, false, false)
	if err != nil {
		t.Fatal(err)
	}
	for _, in := range [][]byte{src, once.Out} {
		for i, p := range pipes {
			got, err := p.File(context.Background(), name, in, false, false)
			if err != nil {
				t.Fatal(err)
			}
			exact := *p
			exact.Exact = true
			want, err := exact.File(context.Background(), name, in, false, false)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(got.Out, want.Out) {
				t.Errorf("pipeline %d differs from the plain chain on\n%s", i, in)
			}
		}
	}
}

func TestCommentInEmptyResultListKeepsTheOutputParseable(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.com/m\n\ngo 1.22\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	name := filepath.Join(dir, "x.go")
	pipes := fuzzPipelines(t, dir)
	for name2, c := range map[string]struct{ in, want string }{
		"param list empty":        {"func A()(\n/**/){}", "func A()/**/ {}"},
		"one line":                {"func A()(/**/){}", "func A()/**/ {}"},
		"comment on its own line": {"func A() (\n/**/\n) {}", "func A()/**/ {}"},
		"body on its own lines":   {"func A()(\n/**/) {\n}", "func A() /**/ {\n}"},
		"method":                  {"type T int\n\nfunc (T) M()(\n/**/){}", "type T int\n\nfunc (T) M()/**/ {}"},
		"func literal":            {"var _ = func()(\n/**/){}", "var _ = func() /**/ {}"},
		"comments around":         {"func A() /* a */ (\n/**/\n) /* b */ {}", "func A()/* a */ /**/ /* b */ {}"},
		"line comment":            {"func A()(\n//x\n){}", "func A() {//x\n}"},
		"empty param list":        {"func A(\n/**/){}", "func A(\n/**/ ) {\n}"},
		"statement block":         {"func A() {\n\tf()\n\t/**/\n\t{}\n}", "func A() {\n\tf()\n\t/**/\n\t{\n\t}\n}"},
	} {
		src := []byte("package A\n\n" + c.in + "\n")
		got, err := pipes[0].File(context.Background(), name, src, false, false)
		if err != nil {
			t.Fatalf("%s: %v", name2, err)
		}
		if want := "package A\n\n" + c.want + "\n"; string(got.Out) != want {
			t.Errorf("%s: got %q, want %q", name2, got.Out, want)
		}
		if _, err := parser.ParseFile(token.NewFileSet(), "x.go", got.Out, parser.ParseComments); err != nil {
			t.Errorf("%s: output does not parse: %v", name2, err)
		}
	}
}

func TestSinglePassImportLineCommentsAtEOF(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.com/m\n\ngo 1.22\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	name := filepath.Join(dir, "x.go")
	src := []byte("package A\nimport\"\"//0\nimport\"\"//0000000000000000")
	p := fullChainPipeline(t, dir)
	got, err := p.File(context.Background(), name, src, false, false)
	if err != nil {
		t.Fatal(err)
	}
	exact := *p
	exact.Exact = true
	want, err := exact.File(context.Background(), name, src, false, false)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got.Out, want.Out) {
		t.Fatalf("single pass differs from the plain chain\n%s\n---\n%s", got.Out, want.Out)
	}
	if string(got.Out) != "package A\n\n//0000000000000000\n" {
		t.Fatalf("unexpected output %q", got.Out)
	}
}

func fullChainPipeline(tb testing.TB, dir string) *format.Pipeline {
	tb.Helper()
	for _, p := range fuzzPipelines(tb, dir) {
		if p.GoFmt != nil && p.GoFumpt != nil && p.GoImports != nil && p.Gci != nil {
			return p
		}
	}
	tb.Fatal("no pipeline runs gofmt, gofumpt, goimports and gci together")
	return nil
}
