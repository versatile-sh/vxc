package format_test

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strconv"
	"testing"

	gofumpt "mvdan.cc/gofumpt/format"

	"github.com/versatile-sh/vxc/fmt/format"
	"github.com/versatile-sh/vxc/fmt/gomod"
)

var fumptOpts = gofumpt.Options{LangVersion: "go1.24", ModulePath: "example.com/m"}

func fumptPipeline(tb testing.TB, simplify, fixedPoint bool) *format.Pipeline {
	tb.Helper()
	proj, err := gomod.Load(gomod.Env{}, tb.TempDir())
	if err != nil {
		tb.Fatal(err)
	}
	p := &format.Pipeline{
		GoFumpt: &format.GoFumpt{LangVersion: fumptOpts.LangVersion, ModulePath: fumptOpts.ModulePath, IgnoreGoMod: true, FixedPoint: fixedPoint},
		Project: proj,
		Exact:   true,
	}
	if simplify {
		p.GoFmt = &format.GoFmt{Simplify: true}
	}
	return p
}

type fumptRefs [8]*format.Pipeline

func newFumptRefs(tb testing.TB) *fumptRefs {
	tb.Helper()
	var r fumptRefs
	for i := range r {
		r[i] = fumptPipeline(tb, i&1 != 0, i&2 != 0)
	}
	return &r
}

func (r *fumptRefs) same(tb testing.TB, src []byte, explicit, simplify, fixedPoint bool) bool {
	tb.Helper()
	i := 0
	if simplify {
		i |= 1
	}
	if fixedPoint {
		i |= 2
	}
	res, err := r[i].File(context.Background(), "a.go", src, explicit, false)
	return err == nil && bytes.Equal(res.Out, src)
}

func (r *fumptRefs) assertSound(tb testing.TB, c *format.Checker, name string, src []byte) bool {
	tb.Helper()
	proved := false
	for _, explicit := range []bool{true, false} {
		for _, simplify := range []bool{false, true} {
			v := c.Fumpt(src, fumptOpts, explicit, simplify)
			if v == format.VerdictUnknown {
				continue
			}
			proved = proved || explicit && !simplify && v == format.VerdictClean
			for _, fixedPoint := range []bool{false, true} {
				if same := r.same(tb, src, explicit, simplify, fixedPoint); same != (v == format.VerdictClean) {
					tb.Errorf("%s: Fumpt(explicit=%v, simplify=%v) = %d but gofumpt (fixed point %v) leaves it unchanged: %v", name, explicit, simplify, v, fixedPoint, same)
				}
			}
		}
	}
	return proved
}

func TestFumptCleanCases(t *testing.T) {
	cases := []struct {
		name, src   string
		want, dirty bool
	}{
		{"formatted", "package a\n\nimport (\n\t\"fmt\"\n\t\"os\"\n\n\t\"example.com/x\"\n)\n\n// T is a type.\ntype T struct {\n\tA int // c\n}\n\nfunc f() error {\n\tx, err := g()\n\tif err != nil {\n\t\treturn err\n\t}\n\tfmt.Println(os.Args, x, 0o7)\n\treturn nil\n}\n", true, false},
		{"var in func", "package a\n\nfunc f() {\n\tvar x = 1\n\t_ = x\n}\n", false, true},
		{"var group of one", "package a\n\nvar (\n\tx = 1\n)\n", false, true},
		{"octal", "package a\n\nconst m = 0755\n", false, true},
		{"comment spacing", "package a\n\n//Foo does.\nfunc Foo() {}\n", false, false},
		{"block leading blank", "package a\n\nfunc f() {\n\n\tg()\n}\n", false, true},
		{"block trailing blank", "package a\n\nfunc f() {\n\tg()\n\n}\n", false, true},
		{"empty block lines", "package a\n\nfunc f() {\n\n}\n", false, true},
		{"interface leading blank", "package a\n\ntype I interface {\n\n\tM()\n}\n", false, false},
		{"field list blank", "package a\n\ntype T struct {\n\n\tA int\n}\n", false, false},
		{"err check gap", "package a\n\nfunc f() error {\n\terr := g()\n\n\tif err != nil {\n\t\treturn err\n\t}\n\treturn nil\n}\n", false, true},
		{"adjacent vars", "package a\n\nvar a = 1\nvar b = 2\n", false, true},
		{"multiline decls touching", "package a\n\nfunc f() {\n\tg()\n}\nfunc h() {\n\tg()\n}\n", false, false},
		{"std after third party", "package a\n\nimport (\n\t\"example.com/x\"\n\t\"fmt\"\n)\n\nvar _, _ = x.Y, fmt.Sprint\n", false, true},
		{"std touching third party", "package a\n\nimport (\n\t\"fmt\"\n\t\"example.com/x\"\n)\n\nvar _, _ = x.Y, fmt.Sprint\n", false, false},
		{"double parens", "package a\n\nvar x = ((1))\n", false, true},
		{"useless parens", "package a\n\nvar x = (y)\n", false, true},
		{"assign on next line", "package a\n\nfunc f() {\n\tx :=\n\t\tg()\n\t_ = x\n}\n", false, true},
		{"composite first on brace line", "package a\n\nvar x = []int{1,\n\t2,\n}\n", false, false},
		{"composite last on brace line", "package a\n\nvar x = []int{\n\t1,\n\t2}\n", false, false},
		{"long multiline case", "package a\n\nfunc f(x int) {\n\tswitch x {\n\tcase aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa,\n\t\tbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb:\n\t}\n}\n", true, false},
		{"multiline case", "package a\n\nfunc f(x int) {\n\tswitch x {\n\tcase 1,\n\t\t2:\n\t}\n}\n", false, false},
		{"signature closing", "package a\n\nfunc f(\n\ta int,\n\tb int) {\n\tg()\n}\n", false, false},
		{"empty field list split", "package a\n\nfunc f(\n) {\n}\n", false, false},
		{"diagnose", "package a\n\n//gofumpt:diagnose\n", false, false},
	}
	refs := newFumptRefs(t)
	var c format.Checker
	for _, tc := range cases {
		src := []byte(tc.src)
		if got := c.FumptClean(src, fumptOpts, true, false); got != tc.want {
			t.Errorf("%s: got %v, want %v", tc.name, got, tc.want)
		}
		if got := c.Fumpt(src, fumptOpts, true, false); got == format.VerdictDirty != tc.dirty {
			t.Errorf("%s: verdict %d, want dirty %v", tc.name, got, tc.dirty)
		}
		refs.assertSound(t, &c, tc.name, src)
	}
}

func gofumptScripts(tb testing.TB) [][]byte {
	tb.Helper()
	paths, _ := filepath.Glob(filepath.Join(modCacheDir(), "mvdan.cc", "gofumpt@v0.12.0", "testdata", "script", "*.txtar"))
	var out [][]byte
	for _, path := range paths {
		data, err := os.ReadFile(path)
		if err != nil {
			tb.Fatal(err)
		}
		for part := range bytes.SplitSeq(data, []byte("\n-- ")) {
			name, body, ok := bytes.Cut(part, []byte(" --\n"))
			if ok && (bytes.HasSuffix(name, []byte(".go")) || bytes.HasSuffix(name, []byte(".golden"))) {
				out = append(out, body)
			}
		}
	}
	return out
}

func TestFumptCleanGofumptScripts(t *testing.T) {
	files := gofumptScripts(t)
	if testing.Short() || len(files) == 0 {
		t.Skip("gofumpt v0.12.0 is not in the module cache")
	}
	refs := newFumptRefs(t)
	var c format.Checker
	proved := 0
	for i, src := range files {
		if refs.assertSound(t, &c, "script file "+strconv.Itoa(i), src) {
			proved++
		}
	}
	t.Logf("files=%d proved=%d", len(files), proved)
	if proved == 0 {
		t.Error("no gofumpt golden file was proved clean")
	}
}

func FuzzFumptClean(f *testing.F) {
	for _, src := range gofumptScripts(f) {
		f.Add(src)
	}
	f.Add([]byte(messySeed))
	f.Add([]byte(unstableFumpt))
	refs := newFumptRefs(f)
	f.Fuzz(func(t *testing.T, src []byte) {
		var c format.Checker
		refs.assertSound(t, &c, "fuzz", src)
	})
}

func BenchmarkFumptClean(b *testing.B) {
	files := benchFiles(b)
	var c format.Checker
	b.ResetTimer()
	for b.Loop() {
		for _, src := range files {
			c.FumptClean(src, fumptOpts, true, false)
		}
	}
}
