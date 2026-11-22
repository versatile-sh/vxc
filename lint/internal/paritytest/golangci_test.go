//go:build parity

package paritytest

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/lint/rules"
)

var golangciLinter = map[string]string{"no-init": "gochecknoinits", "forbid-call": "forbidigo", "deny-import": "depguard"}

const golangciHead = `version: "2"
run:
  timeout: 30m
linters:
  default: none
  enable: [%s]
`

const golangciTail = `  exclusions:
    generated: strict
%s
issues:
  max-issues-per-linter: 0
  max-same-issues: 0
`

// golangciConfig holds, per linter, the settings and exclusions of the Versatile shared golangci config (go-lint golangci/shared.yml).
var golangciConfig = map[string]string{
	"gochecknoinits": `  settings: {}
`,
	"forbidigo": `  settings:
    forbidigo:
      analyze-types: true
      forbid:
        - pattern: '^fmt\.Print.*$'
          msg: write through an injected writer or logger
        - pattern: '^context\.(Background|TODO)$'
          msg: inherit the caller context
`,
	"depguard": `  settings:
    depguard:
      rules:
        no-mocks:
          files: ["**/*_test.go"]
          deny:
            - pkg: github.com/golang/mock
              desc: write a hand fake
            - pkg: go.uber.org/mock
              desc: write a hand fake
            - pkg: github.com/stretchr/testify/mock
              desc: write a hand fake
        one-logger:
          files: ["!**/cmd/**"]
          deny:
            - pkg: log$
              desc: use log/slog
            - pkg: go.uber.org/zap
              desc: use log/slog
            - pkg: github.com/sirupsen/logrus
              desc: use log/slog
            - pkg: github.com/rs/zerolog
              desc: use log/slog
`,
}

const forbidigoExclusions = `    rules:
      - path: '(^|/)(app|cmd)/'
        linters: [forbidigo]
      - path: '(^|/)main\.go$'
        linters: [forbidigo]
      - path: '_test\.go'
        linters: [forbidigo]`

func TestGolangciRulesMatchGolangciLint(t *testing.T) {
	for _, r := range rules.Default() {
		linter, ok := golangciLinter[r.Name()]
		if !ok {
			continue
		}
		t.Run(r.Name(), func(t *testing.T) {
			dir := corpusDir(t)
			excl := ""
			if linter == "forbidigo" {
				excl = forbidigoExclusions
			}
			cfg := filepath.Join(t.TempDir(), "golangci.yml")
			body := fmt.Sprintf(golangciHead, linter) + golangciConfig[linter] + fmt.Sprintf(golangciTail, excl)
			if err := os.WriteFile(cfg, []byte(body), 0o600); err != nil {
				t.Fatal(err)
			}
			cmd := exec.CommandContext(t.Context(), "golangci-lint", "run", "-c", cfg, "--allow-parallel-runners", "--enable-only", linter,
				"--max-issues-per-linter=0", "--max-same-issues=0", "--output.text.path", "stdout",
				"--output.text.print-issued-lines=false", "--output.text.colors=false", "--path-mode", "abs", "./...")
			cmd.Dir = dir
			var stdout, stderr bytes.Buffer
			cmd.Stdout, cmd.Stderr = &stdout, &stderr
			exit := exitCode(t, "golangci-lint", 1, cmd.Run())
			failOnErrors(t, "golangci-lint", stderr.Bytes())
			parity(t, dir, r, "golangci-lint", exit, golangciFindings(t, dir, linter, stdout.Bytes()))
		})
	}
}

// golangciFindings keeps the lines of the linter under test and fails on any other diagnostic, such as a typecheck error.
func golangciFindings(t *testing.T, dir, linter string, raw []byte) []string {
	t.Helper()
	var kept []byte
	suffix := " (" + linter + ")"
	for _, line := range strings.Split(string(raw), "\n") {
		if !findingLine.MatchString(line) {
			continue
		}
		msg, ok := strings.CutSuffix(line, suffix)
		if !ok {
			t.Fatalf("golangci-lint reported a diagnostic of another linter: %s", line)
		}
		kept = append(kept, msg+"\n"...)
	}
	return normalize(t, dir, kept)
}
