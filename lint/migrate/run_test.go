package migrate

import (
	"errors"
	"go/version"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/versatile-sh/vxc/lint/coverage"
)

func golangciIn(t *testing.T, config string) (*Result, error) {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, ".golangci.yml"), []byte(config), 0o600); err != nil {
		t.Fatal(err)
	}
	res, _, err := Golangci(dir, dir)
	return res, err
}

func TestRunGoTurnsLoopclosureOffFromGo122AsGolangciLint(t *testing.T) {
	for _, tc := range []struct {
		goVersion, enable string
		loopclosure       bool
	}{
		{`""`, "", true},
		{`"1.20"`, "", true},
		{`"1.21rc1"`, "", true},
		{`"1.22rc1"`, "", true},
		{`"1.22beta1"`, "", true},
		{`"1.21.9"`, "", true},
		{`"1.22.0"`, "", false},
		{`"1.23rc2"`, "", false},
		{`"1.22"`, "", false},
		{`1.22`, "", false},
		{`"1.22.5"`, "", false},
		{`"1.23"`, "\n      enable: [loopclosure]", false},
		{`"1.21"`, "\n      enable: [loopclosure]", true},
	} {
		t.Run(tc.goVersion+tc.enable, func(t *testing.T) {
			res, err := golangciIn(t, "version: \"2\"\nlinters:\n  default: none\n  enable: [govet]\n  settings:\n    govet:"+tc.enable+"\nrun:\n  go: "+tc.goVersion+"\n")
			if err != nil {
				t.Fatal(err)
			}
			on := strings.Contains(res.Config, "  - loopclosure\n") || strings.Contains(res.Config, "  - govet\n")
			if on != tc.loopclosure {
				t.Fatalf("loopclosure on = %v, want %v:\n%s", on, tc.loopclosure, res.Config)
			}
			if !tc.loopclosure && !strings.Contains(res.Config, "  - printf\n") {
				t.Fatalf("the other govet passes are gone:\n%s", res.Config)
			}
		})
	}
}

func TestRunGoRejectsWhatGolangciLintRejects(t *testing.T) {
	lang := version.Lang(runtime.Version())
	for value, want := range map[string]string{
		`abc`:      ".golangci.yml:6: malformed version: abc",
		`"go1.22"`: ".golangci.yml:6: malformed version: go1.22",
		`"1.99"`:   ".golangci.yml:6: the Go language version (" + lang + ") used to build vxlint is lower than the targeted Go version (1.99)",
	} {
		_, err := golangciIn(t, "version: \"2\"\nlinters:\n  default: none\n  enable: [govet]\nrun:\n  go: "+value+"\n")
		if err == nil || err.Error() != want {
			t.Errorf("run.go %s: error %v, want %q", value, err, want)
		}
	}
}

func TestIssuesExitCodeDecodesAsGolangciLint(t *testing.T) {
	for value, want := range map[string]int{"": 1, "5": 5, "2.5": 2, "true": 1, "false": 0, `""`: 0, "null": 1, `"0x10"`: 16, "010": 8, `"-3"`: -3, "1e2": 100} {
		body := "version: \"2\"\nlinters:\n  default: none\n  enable: [gochecknoinits]\n"
		if value != "" {
			body += "run:\n  issues-exit-code: " + value + "\n"
		}
		res, err := golangciIn(t, body)
		if err != nil || res.ExitCode != want {
			t.Errorf("issues-exit-code %s: %d, %v; want %d", value, res.ExitCode, err, want)
		}
	}
	for value, want := range map[string]string{
		"abc":   "can't load config: can't unmarshal config by viper (flags, file): 1 error(s) decoding:\n\n* " + `cannot parse 'run.issues-exit-code' as int: strconv.ParseInt: parsing "abc": invalid syntax`,
		`"2.5"`: "can't load config: can't unmarshal config by viper (flags, file): 1 error(s) decoding:\n\n* " + `cannot parse 'run.issues-exit-code' as int: strconv.ParseInt: parsing "2.5": invalid syntax`,
		"[1]":   "can't load config: can't unmarshal config by viper (flags, file): 1 error(s) decoding:\n\n* " + `'run.issues-exit-code' expected type 'int', got unconvertible type '[]interface {}', value: '[1]'`,
	} {
		_, err := golangciIn(t, "version: \"2\"\nlinters:\n  default: none\n  enable: [gochecknoinits]\nrun:\n  issues-exit-code: "+value+"\n")
		if err == nil || err.Error() != want {
			t.Errorf("issues-exit-code %s: error %v, want %q", value, err, want)
		}
	}
}

func TestRunTimeoutDecodesAsGolangciLint(t *testing.T) {
	for value, want := range map[string]time.Duration{"": 0, "1ms": time.Millisecond, `"2m"`: 2 * time.Minute, "5": 5, "true": 1, "false": 0, "1.5": 1, `"0s"`: 0} {
		body := "version: \"2\"\nlinters:\n  default: none\n  enable: [gochecknoinits]\n"
		if value != "" {
			body += "run:\n  timeout: " + value + "\n"
		}
		res, err := golangciIn(t, body)
		if err != nil || res.Timeout != want {
			t.Errorf("timeout %s: %v, %v; want %v", value, res.Timeout, err, want)
		}
	}
}

func TestRunConcurrencyIsReadAsGolangciLintReadsIt(t *testing.T) {
	for value, want := range map[string]int{"": 0, "4": 4, `"6"`: 6, "true": 1, "0": 0} {
		body := "version: \"2\"\nlinters:\n  default: none\n  enable: [gochecknoinits]\n"
		if value != "" {
			body += "run:\n  concurrency: " + value + "\n"
		}
		res, err := golangciIn(t, body)
		if err != nil || res.Concurrency != want {
			t.Errorf("concurrency %s: %v, %v; want %v", value, res.Concurrency, err, want)
		}
	}
}

func TestMigrateReportsAnIssuesExitCodeItCannotWrite(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, ".golangci.yml"), []byte("version: \"2\"\nlinters:\n  default: none\n  enable: [gochecknoinits]\nrun:\n  issues-exit-code: 0\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	res, err := Migrate(dir, dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, it := range res.Items {
		if it.Linter == "run.issues-exit-code" && it.Status == Unsupported {
			return
		}
	}
	t.Fatalf("items %v lack run.issues-exit-code", res.Items)
}

func TestNoLintersEnabledFailsAsGolangciLint(t *testing.T) {
	for _, body := range []string{
		"version: \"2\"\nlinters:\n  default: none\n",
		"version: \"2\"\nlinters:\n  default: none\n  enable: [gochecknoinits]\n  disable: [gochecknoinits]\n",
		"version: \"2\"\nlinters:\n  disable: [errcheck, govet, ineffassign, staticcheck, unused]\n",
	} {
		_, err := golangciIn(t, body)
		if err == nil || err.Error() != ".golangci.yml:2: no linters enabled" {
			t.Errorf("%q: error %v, want %q", body, err, ".golangci.yml:2: no linters enabled")
		}
	}
	for _, body := range []string{
		"version: \"2\"\n",
		"version: \"2\"\nlinters:\n  default: none\nformatters:\n  enable: [gofmt]\n",
		"version: \"2\"\nlinters:\n  default: all\n  disable: [errcheck]\n",
		"linters:\n  disable-all: true\n",
	} {
		if _, err := golangciIn(t, body); err != nil {
			t.Errorf("%q: unexpected error %v", body, err)
		}
	}
}

func TestDefaultFastSelectsOnlyFastLinters(t *testing.T) {
	res, err := golangciIn(t, "version: \"2\"\nlinters:\n  default: fast\n")
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range []string{"revive", "bodyclose"} {
		if strings.Contains(res.Config, "  - "+n+"\n") {
			t.Fatalf("default fast must not run %s, which golangci-lint 2.15.0 leaves out of it:\n%s", n, res.Config)
		}
	}
}

func TestAnUnreadableInventoryFailsTheSelectionLoudly(t *testing.T) {
	loadInventory = func() (coverage.Inventory, error) { return coverage.Inventory{}, errors.New("broken") }
	t.Cleanup(func() { loadInventory = coverage.Load })
	for _, body := range []string{
		"version: \"2\"\nlinters:\n  default: all\n",
		"version: \"2\"\nlinters:\n  default: fast\n",
	} {
		_, err := golangciIn(t, body)
		if err == nil || !strings.Contains(err.Error(), "cannot read the golangci-lint linter inventory: broken") || strings.Contains(err.Error(), "no linters enabled") {
			t.Errorf("%q: error %v, want the inventory failure", body, err)
		}
	}
}
