package format_test

import (
	"context"
	"strings"
	"testing"

	gciconfig "github.com/daixiang0/gci/pkg/config"
	gcilog "github.com/daixiang0/gci/pkg/log"

	"github.com/versatile-sh/vxc/fmt/format"
	"github.com/versatile-sh/vxc/fmt/gomod"
)

func TestGciImportCommentAtEndOfFileWithoutNewline(t *testing.T) {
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
		{"two empty imports", "package A\nimport\"\"//0\nimport\"\"//0000000000000000", "package A\n\nimport (\n\t\"\" //0\n\t\"\" //0000000000000000\n)\n\n//0000000000000000\n"},
		{"two empty imports newline", "package A\nimport\"\"//0\nimport\"\"//0000000000000000\n", "package A\n\nimport (\n\t\"\" //0\n\t\"\" //0000000000000000\n)\n\n//0000000000000000\n"},
		{"one import", "package A\nimport\"a\"//0", "package A\n\nimport \"a\" //0\n"},
		{"three imports", "package A\nimport\"b\"//0\nimport\"a\"//0\nimport\"c\"//1", "package A\n\nimport (\n\t\"a\" //0\n\t\"b\" //0\n\t\"c\" //1\n)\n\n//1\n"},
		{"no comment", "package A\nimport\"b\"\nimport\"a\"", "package A\n\nimport (\n\t\"a\"\n\t\"b\"\n)\n"},
		{"last comment short", "package A\nimport\"b\"\nimport\"a\"//x", "package A\n\nimport (\n\t\"a\" //x\n\t\"b\"\n)\n\n//x\n"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p := &format.Pipeline{GoFmt: &format.GoFmt{}, Gci: cfg, Project: proj, TokenCheck: true}
			exact := *p
			exact.Exact = true
			for _, pp := range []*format.Pipeline{p, &exact} {
				res, err := pp.File(context.Background(), dir+"/x.go", []byte(tc.src), false, false)
				if err != nil {
					t.Fatalf("exact=%v: %v", pp.Exact, err)
				}
				if string(res.Out) != tc.want {
					t.Fatalf("exact=%v: got %q, want %q", pp.Exact, res.Out, tc.want)
				}
			}
		})
	}
}

func TestGciAloneRefusesImportCommentAtEndOfFileWithoutNewline(t *testing.T) {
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
	p := &format.Pipeline{Gci: cfg, Project: proj, TokenCheck: true}
	_, err = p.File(context.Background(), dir+"/x.go", []byte("package A\nimport\"\"//0\nimport\"\"//0000000000000000"), false, false)
	if err == nil || !strings.Contains(err.Error(), "slice bounds out of range") {
		t.Fatalf("want gci's own refusal, got %v", err)
	}
}
