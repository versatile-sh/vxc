package build

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBuildReportsTheTestFileErrorGoWouldReportFirst(t *testing.T) {
	badSignature := "package p\n\nimport \"testing\"\n\nfunc TestBad(t *testing.B) {}\n"
	badSyntax := "package p\n\nimport \"testing\"\n\nfunc TestS(t *testing.T) { if 1 +* {} }\n"
	missingImport := "package p\n\nimport (\n\t\"testing\"\n\n\t\"example.com/missing\"\n)\n\nfunc TestS(t *testing.T) { if 1 +* {} }\n"
	cases := []struct {
		name   string
		files  []string
		listed bool
		want   string
	}{
		{"a bad signature before a syntax error falls back", []string{badSignature, badSyntax}, true, "fallback"},
		{"a syntax error before a bad signature is a setup failure", []string{badSyntax, badSignature}, true, "setup"},
		{"a test import that does not resolve wins over a syntax error", []string{missingImport}, false, "unsupported"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			p := Package{ImportPath: "example.com/m/p", Dir: dir, ModulePath: "example.com/m", GoVersion: "1.22", GoFiles: []string{"p.go"}}
			if err := os.WriteFile(filepath.Join(dir, "p.go"), []byte("package p\n"), 0o600); err != nil {
				t.Fatal(err)
			}
			for i, body := range c.files {
				n := string(rune('a'+i)) + "_test.go"
				if err := os.WriteFile(filepath.Join(dir, n), []byte(body), 0o600); err != nil {
					t.Fatal(err)
				}
				p.TestGoFiles = append(p.TestGoFiles, n)
			}
			b := &Batch{env: map[string]string{}, deps: map[string]listed{}}
			if c.listed {
				for _, r := range testRoots(p.ImportPath, []string{"testing"}, Instrument{}, false) {
					b.deps[r] = listed{ImportPath: r, Export: filepath.Join(dir, strings.ReplaceAll(r, "/", "_")+".a")}
				}
			}
			err := Build(t.Context(), Request{Package: p, Binary: filepath.Join(dir, "p.test"), Work: t.TempDir(), Batch: b})
			_, setup := errors.AsType[*TestFileError](err)
			got := "fallback"
			switch {
			case err == nil:
				got = "built"
			case setup:
				got = "setup"
			case errors.Is(err, ErrUnsupported):
				got = "unsupported"
			}
			if got != c.want {
				t.Fatalf("%v: got %s, want %s", err, got, c.want)
			}
		})
	}
}
