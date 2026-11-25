package app_test

import (
	"context"
	"errors"
	"os/exec"
	"strings"
	"testing"
	"time"
)

const unknownKeyBase = "version: \"2\"\nlinters:\n  default: none\n  enable: [errcheck]\n"

func TestAGolangciConfigWithAnUnknownKeyRunsAsGolangciLintRunsIt(t *testing.T) {
	cases := []struct{ name, file, config, key string }{
		{"top level", ".golangci.yml", unknownKeyBase + "lintres: {}\n", "lintres"},
		{"top level v1 key", ".golangci.yml", unknownKeyBase + "linters-settings: {}\n", "linters-settings"},
		{"run", ".golangci.yml", unknownKeyBase + "run:\n  foo: 1\n", "foo"},
		{"run v1 key", ".golangci.yml", unknownKeyBase + "run:\n  skip-dirs: [x]\n", "skip-dirs"},
		{"linters", ".golangci.yml", unknownKeyBase + "  bar: 1\n", "bar"},
		{"linters.settings", ".golangci.yml", unknownKeyBase + "  settings:\n    nosuchlinter: {a: 1}\n", "nosuchlinter"},
		{"linters.settings.errcheck", ".golangci.yml", unknownKeyBase + "  settings:\n    errcheck: {nokey: 1}\n", "nokey"},
		{"linters.exclusions", ".golangci.yml", unknownKeyBase + "  exclusions:\n    zzz: 1\n", "zzz"},
		{"issues", ".golangci.yml", unknownKeyBase + "issues:\n  qqq: 1\n", "qqq"},
		{"issues v1 key", ".golangci.yml", unknownKeyBase + "issues:\n  exclude-use-default: false\n", "exclude-use-default"},
		{"output", ".golangci.yml", unknownKeyBase + "output:\n  qqq: 1\n", "qqq"},
		{"formatters", ".golangci.yml", unknownKeyBase + "formatters:\n  qqq: 1\n", "qqq"},
		{"severity", ".golangci.yml", unknownKeyBase + "severity:\n  qqq: 1\n", "qqq"},
		{"toml top level", ".golangci.toml", "version = \"2\"\nlintres = 1\n[linters]\ndefault = \"none\"\nenable = [\"errcheck\"]\n", "lintres"},
		{"json top level", ".golangci.json", `{"version":"2","lintres":1,"linters":{"default":"none","enable":["errcheck"]}}`, "lintres"},
	}
	_, peer := exec.LookPath("golangci-lint")
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := fixture(t, map[string]string{c.file: c.config, "use.go": "package m\n\nimport \"os\"\n\nfunc Use() { os.Remove(\"x\") }\n"})
			out, errOut, err := lint("-delegate=false", dir)
			if !found(err) || !strings.Contains(out, "use.go:5:") || strings.Contains(errOut, c.key) || strings.Contains(errOut, "did you mean") {
				t.Fatalf("vxlint must run the config and say nothing of the key: err=%v out=%q stderr=%q", err, out, errOut)
			}
			if peer != nil && !testing.Short() {
				ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
				defer cancel()
				cmd := exec.CommandContext(ctx, "golangci-lint", "run", "./...")
				cmd.Dir = dir
				got, runErr := cmd.CombinedOutput()
				var ee *exec.ExitError
				if !errors.As(runErr, &ee) || ee.ExitCode() != 1 || !strings.Contains(string(got), "use.go:5:") || strings.Contains(string(got), c.key) {
					t.Fatalf("golangci-lint run no longer accepts the key silently: %v\n%s", runErr, got)
				}
				verify := exec.CommandContext(ctx, "golangci-lint", "config", "verify")
				verify.Dir = dir
				if verr := verify.Run(); verr == nil {
					t.Fatalf("golangci-lint config verify accepted %s; the schema no longer rejects it", c.key)
				}
			}
		})
	}
}
