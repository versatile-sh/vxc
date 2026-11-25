package app_test

import (
	"os"
	"os/exec"
	"strings"
	"testing"
)

func TestFormatterFailureWarnsLikeGolangciLintFmt(t *testing.T) {
	cases := []struct {
		name, set, src, warn string
	}{
		{"gci alone on valid Go gci cannot assemble", "gci", "package A\nimport (\"b\"\n\"a\")\n",
			"level=warning msg=\"(gci) formatting file x.go: 3:6: expected ';', found \\\"b\\\"\"\n"},
		{"gci alone on input that is not Go", "gci", "package A\nimport\"a\"\nfunc {\n",
			"level=warning msg=\"(gci) formatting file x.go: x.go:3:6: expected 'IDENT', found '{'\"\n"},
		{"gofmt and gci on input that is not Go", "gofmt,gci", "package A\nimport\"a\"\nfunc {\n",
			"level=warning msg=\"(gofmt) formatting file x.go: x.go:3:6: expected 'IDENT', found '{'\"\n" +
				"level=warning msg=\"(gci) formatting file x.go: x.go:3:6: expected 'IDENT', found '{'\"\n"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			tr := newTree(t, map[string]string{"x.go": c.src})
			for range 2 {
				out, errOut, err := tr.run("", "-enable", c.set, "-l", "x.go")
				if err != nil || out != "" || errOut != c.warn {
					t.Fatalf("-l: out=%q stderr=%q err=%v, want warning %q and exit 0", out, errOut, err, c.warn)
				}
			}
			if _, errOut, err := tr.run("", "-enable", c.set, "-w", "x.go"); err != nil || errOut != c.warn || tr.read("x.go") != c.src {
				t.Fatalf("-w: stderr=%q err=%v file=%q, want warning, exit 0 and the file untouched", errOut, err, tr.read("x.go"))
			}
			peer, err := exec.LookPath("golangci-lint")
			if err != nil {
				return
			}
			if err := os.WriteFile("x.go", []byte(c.src), 0o600); err != nil {
				t.Fatal(err)
			}
			cfg := "version: \"2\"\nformatters:\n  enable: [" + strings.ReplaceAll(c.set, ",", ", ") + "]\n"
			if err := os.WriteFile(".golangci.yml", []byte(cfg), 0o600); err != nil {
				t.Fatal(err)
			}
			cmd := exec.Command(peer, "fmt", "x.go")
			var stderr strings.Builder
			cmd.Stderr = &stderr
			if err := cmd.Run(); err != nil || stderr.String() != c.warn {
				t.Fatalf("golangci-lint fmt: stderr=%q err=%v, recorded golden %q is stale", stderr.String(), err, c.warn)
			}
		})
	}
}

func TestFormatterFailureOutsideGciKeepsGofmtExit(t *testing.T) {
	tr := newTree(t, map[string]string{"x.go": "package A\nfunc {\n"})
	if _, errOut, err := tr.run("", "-enable", "gofmt", "x.go"); err == nil || !strings.Contains(errOut, "expected 'IDENT'") {
		t.Fatalf("stderr=%q err=%v, want gofmt's failure", errOut, err)
	}
}
