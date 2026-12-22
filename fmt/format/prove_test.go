package format_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/fmt/format"
	"github.com/versatile-sh/vxc/fmt/gomod"
	"github.com/versatile-sh/vxc/fmt/internal/lines"
)

func TestProveReadsTheLanguageVersionOfTheModule(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.com/m\n\ngo 1.24\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	proj, err := gomod.Load(gomod.Env{}, dir)
	if err != nil {
		t.Fatal(err)
	}
	p := format.Pipeline{Project: proj, TokenCheck: true, GoFmt: &format.GoFmt{}, GoFumpt: &format.GoFumpt{}}
	name, src := filepath.Join(dir, "x.go"), []byte("package p\n\nconst m = 0755\n")
	if p.Prove(t.Context(), new(format.Checker), name, src).GoFumpt {
		t.Error("a literal gofumpt rewrites under go 1.24 is proved clean")
	}
	if !p.Prove(t.Context(), new(format.Checker), name, []byte("package p\n\nconst m = 0o755\n")).GoFumpt {
		t.Error("a clean file is not proved")
	}
}

func TestProveNeedsNoProjectWhenItIgnoresTheModule(t *testing.T) {
	p := format.Pipeline{TokenCheck: true, GoFmt: &format.GoFmt{}, GoFumpt: &format.GoFumpt{IgnoreGoMod: true, LangVersion: "go1.24"}}
	if got := p.Prove(t.Context(), new(format.Checker), "x.go", []byte("package p\n")); !got.GoFmt || !got.GoFumpt {
		t.Errorf("proof %+v, want gofmt and gofumpt clean", got)
	}
}

func TestANilCheckerProvesImports(t *testing.T) {
	var c *format.Checker
	if !c.ImportsClean([]byte("package p\n"), false, "", false) {
		t.Error("a file without imports is not proved clean")
	}
}

func TestGolinesReindentsALineDirectiveAwayFromTheLongLine(t *testing.T) {
	cfg := lines.Default()
	src := []byte("package p\n\nfunc f() {\n//line b.go:99\n\tprintln()\n}\n\nconst s = \"" + strings.Repeat("0", 100) + "\"\n")
	want, err := lines.Upstream(src, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if string(want) == string(src) {
		t.Fatal("golines leaves the file, so this case proves nothing")
	}
	proj, err := gomod.Load(gomod.Env{}, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for _, exact := range []bool{false, true} {
		p := format.Pipeline{Project: proj, TokenCheck: true, Exact: exact, Golines: &cfg}
		if res, err := p.File(t.Context(), "x.go", src, true, false); err != nil || string(res.Out) != string(want) {
			t.Errorf("exact %v: %v\n%s", exact, err, res.Out)
		}
	}
}
