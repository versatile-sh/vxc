package goimports

import (
	"context"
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
		{"rand.Int", "crypto/rand"},
	} {
		src := []byte("package p\n\nvar _ = " + tc.use + "\n")
		for range 40 {
			got, err := Process(context.Background(), filepath.Join(t.TempDir(), "p.go"), src, &Options{Comments: true, TabIndent: true, TabWidth: 8}, nil, "")
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(string(got), "import \""+tc.want+"\"\n") {
				t.Fatalf("%s: want the import of %s:\n%s", tc.use, tc.want, got)
			}
		}
	}
}
