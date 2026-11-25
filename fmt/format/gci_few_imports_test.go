package format_test

import (
	"context"
	"testing"

	gciconfig "github.com/daixiang0/gci/pkg/config"
	gcilog "github.com/daixiang0/gci/pkg/log"

	"github.com/versatile-sh/vxc/fmt/format"
	"github.com/versatile-sh/vxc/fmt/gomod"
	"github.com/versatile-sh/vxc/fmt/internal/lines"
)

func TestGciWithoutGofmtFormatsFilesWithAtMostOneImport(t *testing.T) {
	gcilog.InitLogger()
	dir := t.TempDir()
	proj, err := gomod.Load(gomod.Env{}, dir)
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := gciconfig.YamlConfig{SectionStrings: []string{"standard", "default"}}.Parse()
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct{ name, src, want string }{
		{"no import", "package A\nvar  x=1\n", "package A\n\nvar x = 1\n"},
		{"one import", "package A\nimport\"a\"\n", "package A\n\nimport \"a\"\n"},
		{"one import without final newline", "package A\nimport\"a\"", "package A\n\nimport \"a\"\n"},
		{"one grouped import", "package A\nimport(\n\"a\"\n)\nvar  x=1\n", "package A\n\nimport (\n\t\"a\"\n)\n\nvar x = 1\n"},
		{"one import with comments", "// doc\npackage A\n// imp\nimport   \"a\" // trail\n/* c */\nvar  x=1\n", "// doc\npackage A\n\n// imp\nimport \"a\" // trail\n/* c */\nvar x = 1\n"},
		{"cgo and one import", "package A\n// #include <stdio.h>\nimport \"C\"\nimport\"a\"\nvar  x=a.X\n", "package A\n\n// #include <stdio.h>\nimport \"C\"\nimport \"a\"\n\nvar x = a.X\n"},
		{"cgo only", "package A\nimport \"C\"\nvar  x=1\n", "package A\n\nimport \"C\"\n\nvar x = 1\n"},
		{"one import no simplify", "package A\nimport\"a\"\nvar  x=[]T{T{1}}\nfunc F(){for _ = range a.X {}}\n", "package A\n\nimport \"a\"\n\nvar x = []T{T{1}}\n\nfunc F() {\n\tfor _ = range a.X {\n\t}\n}\n"},
		{"one import crlf", "package A\r\nimport\"a\"\r\nvar  x=1\r\n", "package A\n\nimport \"a\"\n\nvar x = 1\n"},
	}
	golines := lines.Default()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			for _, p := range []format.Pipeline{
				{Gci: cfg, Project: proj, TokenCheck: true},
				{Gci: cfg, Project: proj, TokenCheck: true, Exact: true},
				{Gci: cfg, Golines: &golines, Project: proj, TokenCheck: true},
			} {
				res, err := p.File(context.Background(), dir+"/x.go", []byte(tc.src), false, false)
				if err != nil {
					t.Fatalf("exact=%v golines=%v: %v", p.Exact, p.Golines != nil, err)
				}
				if string(res.Out) != tc.want {
					t.Fatalf("exact=%v golines=%v: got %q, want %q", p.Exact, p.Golines != nil, res.Out, tc.want)
				}
			}
		})
	}
}
