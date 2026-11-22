package app_test

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/versatile-sh/go-versatile/app"
)

func TestMutateRunsAnExternalToolAndParsesItsDiagnostics(t *testing.T) {
	bin := t.TempDir()
	script := "#!/bin/sh\necho \"$PWD/lib/lib.go:1:1: noise\"\necho \"core/core.go:2:3: other\"\nexit 3\n"
	if err := os.WriteFile(filepath.Join(bin, "vlint"), []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	var out bytes.Buffer
	args := []string{"mutate", "-corpus", mutateCorpus(t), "-rule", "clock-seam", "-n", "3", "-tools", "gvlint,vlint", "-work", t.TempDir()}
	if err := app.Bench(args, &out, &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"baseline vlint: 2 findings", "vlint     recall 0/3", "gvlint    recall 3/3", "b=3 (only gvlint) c=0", "exact binomial"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("report lacks %q:\n%s", want, out.String())
		}
	}
}
