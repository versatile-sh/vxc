package goimports

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAMissingImportTwoStandardPackagesProvideIsAlwaysTheSame(t *testing.T) {
	for _, tc := range []struct{ use, want string }{
		{"template.New", "html/template"},
		{"template.HTMLEscapeString", "html/template"},
		{"scanner.Scanner{}", "go/scanner"},
		{"scanner.TokenString", "text/scanner"},
		{"pprof.StartCPUProfile", "runtime/pprof"},
		{"pprof.Profile", "net/http/pprof"},
		{"rand.Int", "crypto/rand"},
	} {
		src := []byte("package p\n\nvar _ = " + tc.use + "\n")
		for range 40 {
			got, err := Process(t.Context(), filepath.Join(t.TempDir(), "p.go"), src, &Options{Comments: true, TabIndent: true, TabWidth: 8}, nil, "")
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(string(got), "import \""+tc.want+"\"\n") {
				t.Fatalf("%s: want the import of %s:\n%s", tc.use, tc.want, got)
			}
		}
	}
}

func TestAMissingV2DoesNotMoveOtherStandardImports(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "a.go"), []byte("package p\n\nimport v2 \"example.com/m/v2\"\n\nvar _ = v2.F\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	src := []byte("package p\n\nvar _ = rand.Int\nvar _ = v2.F\nvar _ = json.Marshal\n")
	for range 40 {
		got, err := Process(t.Context(), filepath.Join(dir, "p.go"), src, &Options{Comments: true, TabIndent: true, TabWidth: 8}, nil, "")
		if err != nil {
			t.Fatal(err)
		}
		for _, want := range []string{"\"crypto/rand\"", "\"encoding/json\"", "v2 \"example.com/m/v2\""} {
			if !strings.Contains(string(got), want) {
				t.Fatalf("want the import of %s:\n%s", want, got)
			}
		}
	}
}
