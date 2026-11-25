package migrate_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/lint/migrate"
)

func gosmopolitanConfig(t *testing.T, settings string) (*migrate.Result, error) {
	t.Helper()
	dir := t.TempDir()
	cfg := "version: \"2\"\nlinters:\n  default: none\n  enable: [gosmopolitan]\n  settings:\n    gosmopolitan:\n" + settings
	if err := os.WriteFile(filepath.Join(dir, ".golangci.yml"), []byte(cfg), 0o600); err != nil {
		t.Fatal(err)
	}
	res, _, err := migrate.Golangci(dir, dir)
	return res, err
}

func TestGosmopolitanSettingsAreWrittenAsTypedOptions(t *testing.T) {
	res, err := gosmopolitanConfig(t, "      allow-time-local: \"T\"\n      escape-hatches: a/b.T\n      watch-for-scripts: [Han, Cyrillic]\n      ignore-tests: true\n")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"- gosmopolitan", "gosmopolitan:", "allow-time-local: true", "- a/b.T", "- Cyrillic"} {
		if !strings.Contains(res.Config, want) {
			t.Errorf("config lacks %q:\n%s", want, res.Config)
		}
	}
	if strings.Contains(res.Config, "ignore-tests") {
		t.Errorf("ignore-tests must not be written:\n%s", res.Config)
	}
}

func TestGosmopolitanDefaultsWriteNoOptions(t *testing.T) {
	res, err := gosmopolitanConfig(t, "      watch-for-scripts: []\n")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(res.Config, "typed-options") || !strings.Contains(res.Config, "- gosmopolitan") {
		t.Fatalf("config:\n%s", res.Config)
	}
}

func TestGosmopolitanSettingErrorsStopTheMigration(t *testing.T) {
	for settings, want := range map[string]string{
		"      allow-time-local: yes-please\n": "strconv.ParseBool",
		"      watch-for-scripts: [Klingon]\n": "invalid Unicode script name: Klingon",
		"      escape-hatches: {a: b}\n":       "expected type 'string'",
	} {
		if _, err := gosmopolitanConfig(t, settings); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q: err = %v, want %q", settings, err, want)
		}
	}
}
