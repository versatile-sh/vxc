package conformance

import (
	"bytes"
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/versatile-sh/vxc/kit/peers"
)

// Linters maps a vxlint rule to the golangci-lint linter it ports.
var Linters = map[string]string{"no-init": "gochecknoinits", "forbid-call": "forbidigo", "deny-import": "depguard", "nolint-unused": "nolintlint"}

// VlintRules are the vxlint rules ported from vlint, each run there with the flag of its name without dashes.
var VlintRules = []string{"doc-comment", "adr-ref", "clock-seam", "env-root", "layout"}

var (
	location     = regexp.MustCompile(`^(\S+\.go):(\d+):(\d+): (.*)$`)
	crashed      = regexp.MustCompile(`(?m)^(panic: |fatal error: |goroutine \d+ \[)`)
	nolintUnused = regexp.MustCompile("^directive `.*` is unused for linter \"([a-z0-9]+)\"$")
)

type ran struct {
	stdout, stderr []byte
	exit           int
}

func command(ctx context.Context, dir string, env []string, name string, args ...string) (ran, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Dir, cmd.Env = dir, env
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	r := ran{stdout: stdout.Bytes(), stderr: stderr.Bytes()}
	if crashed.Match(r.stderr) || crashed.Match(r.stdout) {
		return r, fmt.Errorf("%s crashed: %s", name, bytes.TrimSpace(append(r.stdout, r.stderr...)))
	}
	var ee *exec.ExitError
	switch {
	case errors.As(err, &ee) && ee.ExitCode() >= 0:
		r.exit = ee.ExitCode()
	case err != nil:
		return r, err
	}
	return r, nil
}

// Env is the environment every side runs in: base, the caller's, with the go command pinned offline to the local toolchain
// and its build settings cleared, then the scenario's own variables.
func Env(base []string, s *Scenario) []string {
	drop := []string{"GOFLAGS", "GOWORK", "GOOS", "GOARCH", "CGO_ENABLED", "GOPROXY", "GOTOOLCHAIN", "GOSUMDB", "GONOSUMDB", "GOPRIVATE", "GOEXPERIMENT"}
	var env []string
	for _, kv := range base {
		k, _, _ := strings.Cut(kv, "=")
		if !slices.Contains(drop, k) {
			env = append(env, kv)
		}
	}
	env = append(env, "GOPROXY=off", "GOTOOLCHAIN=local", "GOSUMDB=off", "GOFLAGS=")
	return append(env, s.Env...)
}

func lines(raw []byte) []string {
	var out []string
	for _, l := range strings.Split(string(raw), "\n") {
		if l = strings.TrimRight(l, "\r"); l != "" {
			out = append(out, l)
		}
	}
	return out
}

var pins = func() peers.Pins {
	p, err := peers.Load()
	if err != nil {
		panic(err)
	}
	return p
}()

// Pinned is a Side.Version that reads the installed peer and fails when it is not the version peers.toml pins.
func Pinned(name string) func(ctx context.Context) (string, error) {
	return func(ctx context.Context) (string, error) { return pins.Verify(ctx, name) }
}

// PinnedEmbedded is Pinned for a tool that runs inside golangci-lint: both golangci-lint and what it embeds must be as peers.toml says.
func PinnedEmbedded(tool string) func(ctx context.Context) (string, error) {
	return func(ctx context.Context) (string, error) {
		v, err := pins.Verify(ctx, "golangci-lint")
		if err != nil {
			return "", err
		}
		e, err := pins.VerifyEmbedded(ctx, tool)
		if err != nil {
			return "", err
		}
		return v + " embedding " + tool + " " + e, nil
	}
}

// Vxlint is the vxlint side: the binary at bin, run with -rules from the scenario (nolint-unused turned on through a
// written .vxlint.yml), -no-config unless it has one, and its args. Each file's parse error is an error line.
func Vxlint(base []string, bin string) Side {
	return Side{
		Name:    "vxlint",
		Version: func(context.Context) (string, error) { return "vxlint (this checkout)", nil },
		Run: func(ctx context.Context, dir string, s *Scenario) (Observation, error) {
			var args []string
			rules := slices.DeleteFunc(slices.Clone(s.Rules), func(r string) bool { return r == "nolint-unused" })
			if len(rules) > 0 {
				args = append(args, "-rules", strings.Join(rules, ","))
			}
			switch {
			case s.Has(".vxlint.yml"), slices.Contains(s.Tags, "read-through"):
			case len(rules) < len(s.Rules):
				if err := os.WriteFile(filepath.Join(dir, ".vxlint.yml"), []byte("rules:\n  nolint-unused: error\n"), 0o600); err != nil {
					return Observation{}, err
				}
			default:
				args = append(args, "-no-config")
			}
			if slices.Contains(s.Peers, "vlint") {
				args = append(args, "-uniq-by-line=false")
			}
			args = append(append(args, s.Args...), cmp.Or(s.Target, "."))
			r, err := command(ctx, dir, Env(base, s), bin, args...)
			if err != nil {
				return Observation{}, err
			}
			o := Observation{Lines: lines(r.stdout), Reason: strings.TrimSpace(string(r.stderr))}
			switch r.exit {
			case 0:
				o.Class = Clean
			case 1:
				o.Class = Findings
			case 2, 3:
				o.Class = Errored
			default:
				return o, fmt.Errorf("vxlint exited %d: %s", r.exit, r.stderr)
			}
			for _, l := range lines(r.stderr) {
				if location.MatchString(l) {
					o.Lines = append(o.Lines, "error: "+l)
				}
			}
			return o, nil
		},
	}
}

// GolangciLint is the golangci-lint side: the scenario's .golangci.yml, or one built from the shared settings of the
// linters its rules port. A typecheck issue or a logged error is the error class; a go/parser issue is an error line.
func GolangciLint(base []string) Side {
	return Side{
		Name:    "golangci-lint",
		Version: Pinned("golangci-lint"),
		Run: func(ctx context.Context, dir string, s *Scenario) (Observation, error) {
			cfg := filepath.Join(dir, ".golangci.yml")
			if !s.Has(".golangci.yml") {
				if err := os.WriteFile(cfg, []byte(GolangciConfig(s.Rules)), 0o600); err != nil {
					return Observation{}, err
				}
			}
			env := append(Env(base, s), "GOLANGCI_LINT_CACHE="+golangciCache(s))
			if slices.Contains(s.Tags, "read-through") {
				return golangciText(ctx, dir, env, cfg, s)
			}
			r, err := command(ctx, dir, env, "golangci-lint", append(append([]string{"run", "--allow-parallel-runners", "-c", cfg,
				"--max-issues-per-linter=0", "--max-same-issues=0", "--output.json.path=stdout", "--show-stats=false", "--path-mode=abs"}, golangciArgs(s.Args)...), cmp.Or(s.Target, "./..."))...)
			if err != nil {
				return Observation{}, err
			}
			o := Observation{Reason: strings.TrimSpace(string(r.stderr))}
			var report struct {
				Issues []struct {
					FromLinter, Text string
					Pos              struct {
						Filename     string
						Line, Column int
					}
				}
			}
			out := bytes.TrimSpace(r.stdout)
			if len(out) > 0 {
				if err := json.Unmarshal(out, &report); err != nil {
					return o, fmt.Errorf("golangci-lint output: %w: %s", err, out)
				}
			}
			typed := slices.Contains(s.Args, "-typed")
			typecheck := false
			for _, is := range report.Issues {
				pos := fmt.Sprintf("%s:%d", is.Pos.Filename, is.Pos.Line)
				if is.Pos.Column > 0 {
					pos += fmt.Sprintf(":%d", is.Pos.Column)
				}
				switch is.FromLinter {
				case "typecheck":
					o.Reason += "\n" + is.Text
					typecheck = typecheck || !typed
					switch {
					case typed:
						for _, l := range strings.Split(is.Text, "\n") {
							if m := compilerLine.FindStringSubmatch(l); m != nil {
								o.Lines = append(o.Lines, filepath.Join(filepath.Dir(is.Pos.Filename), m[1])+":"+m[2]+": "+m[3])
							}
						}
					case strings.Contains(is.Text, "\n"), strings.HasPrefix(is.Text, "syntax error"):
					default:
						o.Lines = append(o.Lines, "error: "+pos+": "+is.Text)
					}
				default:
					o.Lines = append(o.Lines, pos+": "+is.Text)
				}
			}
			switch {
			case r.exit == 0 && !strings.Contains(o.Reason, "level=error"):
				o.Class = Clean
			case r.exit == 1 && !typecheck:
				o.Class = Findings
			default:
				o.Class = Errored
			}
			return o, nil
		},
	}
}

var sharedFlags = []string{"-new", "-new-from-rev", "-new-from-patch", "-new-from-merge-base", "-whole-files"}

func golangciText(ctx context.Context, dir string, env []string, cfg string, s *Scenario) (Observation, error) {
	r, err := command(ctx, dir, env, "golangci-lint", append(append([]string{"run", "--allow-parallel-runners", "-c", cfg,
		"--max-issues-per-linter=0", "--max-same-issues=0", "--output.text.path=stdout"}, golangciArgs(s.Args)...), cmp.Or(s.Target, "./..."))...)
	if err != nil {
		return Observation{}, err
	}
	o := Observation{Lines: lines(r.stdout), Reason: strings.TrimSpace(string(r.stderr))}
	switch {
	case r.exit == 0 && !strings.Contains(o.Reason, "level=error"):
		o.Class = Clean
	case r.exit == 1 && !strings.Contains(o.Reason, "level=error"):
		o.Class = Findings
	default:
		o.Class = Errored
	}
	return o, nil
}

func golangciArgs(args []string) []string {
	var out []string
	for _, a := range args {
		name, _, _ := strings.Cut(a, "=")
		if slices.Contains(sharedFlags, name) {
			out = append(out, "-"+a)
		}
	}
	return out
}

var compilerLine = regexp.MustCompile(`^\./(\S+?):(\d+:\d+): (.*)$`)

func golangciCache(s *Scenario) string {
	h := sha256.Sum256([]byte(strings.Join(s.Env, "\x00")))
	return filepath.Join(os.TempDir(), "vxc-conform-golangci-"+hex.EncodeToString(h[:8]))
}

// NolintText rewrites a nolintlint unused-directive message into the text of vxlint's nolint-unused rule.
func NolintText(line string) string {
	pos, msg, ok := strings.Cut(line, ": directive `")
	if !ok {
		return line
	}
	if m := nolintUnused.FindStringSubmatch("directive `" + msg); m != nil {
		return pos + ": //nolint directive for " + ruleOf(m[1]) + " suppresses nothing"
	}
	return line
}

func ruleOf(linter string) string {
	for rule, l := range Linters {
		if l == linter {
			return rule
		}
	}
	return linter
}

// Vlint is the vlint side: one flag per rule ported from it. Exit 3 is findings; of its load errors, the first one
// of each file is kept, which is the one go/parser and vxlint report.
func Vlint(base []string) Side {
	return Side{
		Name:    "vlint",
		Version: Pinned("vlint"),
		Run: func(ctx context.Context, dir string, s *Scenario) (Observation, error) {
			var args []string
			for _, r := range s.Rules {
				if !slices.Contains(VlintRules, r) {
					return Observation{}, fmt.Errorf("rule %s has no vlint analyzer", r)
				}
				args = append(args, "-"+strings.ReplaceAll(r, "-", ""))
			}
			r, err := command(ctx, dir, Env(base, s), "vlint", append(args, "./...")...)
			if err != nil {
				return Observation{}, err
			}
			o := Observation{Reason: strings.TrimSpace(string(r.stderr))}
			seen := map[string]bool{}
			for _, l := range lines(append(r.stdout, r.stderr...)) {
				m := location.FindStringSubmatch(l)
				switch {
				case m == nil:
				case r.exit == 3:
					o.Lines = append(o.Lines, strings.TrimPrefix(l, "./"))
				case !seen[m[1]] && !strings.HasPrefix(m[4], "syntax error"):
					seen[m[1]] = true
					o.Lines = append(o.Lines, "error: "+l)
				}
			}
			switch r.exit {
			case 0:
				o.Class = Clean
			case 3:
				o.Class = Findings
			default:
				o.Class = Errored
			}
			return o, nil
		},
	}
}

// GolangciConfig is the shared Versatile golangci-lint config for the linters the rules port: vxlint's exclusions
// (generated files; forbidigo in app/, cmd/, main.go) and golangci-lint's default of one issue per line, as vxlint reports.
func GolangciConfig(rules []string) string {
	var enable []string
	var settings strings.Builder
	for _, r := range rules {
		if l, ok := Linters[r]; ok {
			enable = append(enable, l)
			settings.WriteString(golangciSettings[l])
		}
	}
	return fmt.Sprintf(`version: "2"
linters:
  default: none
  enable: [%s]
  settings:
%s  exclusions:
    generated: strict
    rules:
      - path: '(^|/)(app|cmd)/'
        linters: [forbidigo]
      - path: '(^|/)main\.go$'
        linters: [forbidigo]
issues:
  max-issues-per-linter: 0
  max-same-issues: 0
`, strings.Join(enable, ", "), settings.String())
}

var golangciSettings = map[string]string{
	"gochecknoinits": "",
	"nolintlint":     "",
	"forbidigo": `    forbidigo:
      analyze-types: true
      forbid:
        - pattern: '^fmt\.Print.*$'
          msg: write through an injected writer or logger
        - pattern: '^context\.(Background|TODO)$'
          msg: inherit the caller context
`,
	"depguard": `    depguard:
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
