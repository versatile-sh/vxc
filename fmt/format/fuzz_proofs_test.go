package format_test

import (
	"bytes"
	"context"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"testing"

	gciconfig "github.com/daixiang0/gci/pkg/config"
	"github.com/daixiang0/gci/pkg/gci"
	gcilog "github.com/daixiang0/gci/pkg/log"

	"github.com/versatile-sh/vxc/fmt/format"
	"github.com/versatile-sh/vxc/fmt/gomod"
)

var importsSeeds = []string{
	messySeed,
	"package p\n\nimport (\n\t\"fmt\"\n\t\"os\"\n)\n\nvar _ = fmt.Sprint(os.Args)\n",
	"package p\n\nimport (\n\t\"fmt\"\n\t\"os\"\n)\n\nvar _ = fmt.Sprint\n",
	"package p\n\nimport \"fmt\"\n\nvar _ = os.Args\n",
	"package p\n\nimport (\n\t\"fmt\"\n\n\t\"example.com/x\"\n)\n\nvar _ = fmt.Sprint(x.Y)\n",
	"package p\n\nimport (\n\t\"example.com/x\"\n\t\"fmt\"\n)\n\nvar _ = fmt.Sprint(x.Y)\n",
	"package p\n\nimport (\n\t_ \"embed\"\n)\n\n//go:embed a.txt\nvar s string\n",
	"package p\n\nimport \"embed\"\n\n//go:embed a.txt\nvar s string\nvar _ embed.FS\n",
	"package p\n\nimport (\n\tf \"fmt\"\n\t\"os\"\n)\n\nfunc g(f int) { _ = os.Args; _ = f.X }\n",
	"package p\n\nimport (\n\t\"fmt\" // c\n\t\"os\"\n)\n\nvar _, _ = fmt.Sprint, os.Args\n",
	"package p\n\nimport (\n\t\"math/rand/v2\"\n)\n\nvar _ = rand.IntN\n",
	"package p\n\nimport \"C\"\nimport \"fmt\"\n\nvar _ = fmt.Sprint\n",
}

func FuzzImportsClean(f *testing.F) {
	for _, s := range importsSeeds {
		f.Add([]byte(s), false)
		f.Add([]byte(s), true)
	}
	dir := f.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.com/m\n\ngo 1.22\n"), 0o600); err != nil {
		f.Fatal(err)
	}
	proj, err := gomod.Load(gomod.Env{}, dir)
	if err != nil {
		f.Fatal(err)
	}
	source := &gomod.Source{Project: proj, Index: &gomod.Index{}}
	name := filepath.Join(dir, "x.go")
	var c format.Checker
	f.Fuzz(func(t *testing.T, src []byte, formatOnly bool) {
		if _, err := parser.ParseFile(token.NewFileSet(), "x.go", src, parser.ParseComments); err != nil {
			return
		}
		if !c.ImportsClean(src, false, "example.com", formatOnly) {
			return
		}
		p := &format.Pipeline{GoImports: &format.GoImports{LocalPrefix: "example.com", FormatOnly: formatOnly}, Project: proj, Source: source, Exact: true}
		res, err := p.File(context.Background(), name, src, false, false)
		if err != nil || !bytes.Equal(res.Out, src) {
			t.Fatalf("ImportsClean is true but goimports changes the file (err %v, formatOnly %v)\n%s", err, formatOnly, src)
		}
	})
}

func FuzzGciFormat(f *testing.F) {
	for _, s := range gciStoreCases {
		f.Add([]byte(s))
	}
	f.Add([]byte(messySeed))
	gcilog.InitLogger()
	cfg, err := gciconfig.YamlConfig{SectionStrings: []string{"standard", "default", "prefix(example.com)"}}.Parse()
	if err != nil {
		f.Fatal(err)
	}
	var c format.Checker
	f.Fuzz(func(t *testing.T, src []byte) {
		if _, err := parser.ParseFile(token.NewFileSet(), "x.go", src, parser.ParseComments); err != nil {
			return
		}
		out, ok := c.GciFormat(src, cfg)
		if !ok {
			return
		}
		_, want, err := gci.LoadFormat(src, "x.go", *cfg)
		if err != nil || !bytes.Equal(out, want) {
			t.Fatalf("GciFormat differs from gci (err %v)\nsrc:\n%s\ngot:\n%s\nwant:\n%s", err, src, out, want)
		}
	})
}
