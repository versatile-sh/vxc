package migrate_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/lint/migrate"
)

func migrateConfigFile(t *testing.T, cfg string) (*migrate.Result, error) {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, ".golangci.yml"), []byte(cfg), 0o600); err != nil {
		t.Fatal(err)
	}
	res, _, err := migrate.Golangci(dir, dir)
	return res, err
}

func hasItem(res *migrate.Result, linter string, st migrate.Status) bool {
	for _, it := range res.Items {
		if it.Linter == linter && it.Status == st {
			return true
		}
	}
	return false
}

func TestSeverityRulePathExceptIsWrittenAsASeverity(t *testing.T) {
	res, err := migrateConfigFile(t, "version: \"2\"\nlinters:\n  default: none\n  enable: [gochecknoinits]\nseverity:\n  default: error\n  rules:\n    - linters: [gochecknoinits]\n      path-except: \"^a/\"\n      severity: warning\n")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(res.Config, "severities:") || !strings.Contains(res.Config, "path-except: ^a/") || !strings.Contains(res.Config, "level: warn") || !strings.Contains(res.Config, "no-init") {
		t.Errorf("a severity rule with path-except is not written per file:\n%s", res.Config)
	}
}

func TestSeverityRulePathAndPathExceptIsAnError(t *testing.T) {
	_, err := migrateConfigFile(t, "version: \"2\"\nlinters:\n  default: none\n  enable: [govet]\nseverity:\n  default: error\n  rules:\n    - linters: [govet]\n      path: \"^b/\"\n      path-except: \"^a/\"\n      severity: warning\n")
	if err == nil || !strings.Contains(err.Error(), "error in severity rule #0: path and path-except should not be set at the same time") {
		t.Fatalf("err = %v, want golangci-lint's path and path-except error", err)
	}
}

func TestSeverityRuleInvalidPathExceptIsAnError(t *testing.T) {
	_, err := migrateConfigFile(t, "version: \"2\"\nlinters:\n  default: none\n  enable: [govet]\nseverity:\n  default: error\n  rules:\n    - linters: [govet]\n      path-except: \"(\"\n      severity: warning\n")
	if err == nil || !strings.Contains(err.Error(), "error in severity rule #0: invalid path-except regex") {
		t.Fatalf("err = %v, want the invalid path-except regex error", err)
	}
}

func TestFormatterExclusionsAreNoted(t *testing.T) {
	res, err := migrateConfigFile(t, "version: \"2\"\nlinters:\n  default: none\n  enable: [govet]\nformatters:\n  exclusions:\n    paths: [\"^gen/\"]\n    warn-unused: true\n")
	if err != nil {
		t.Fatal(err)
	}
	if !hasItem(res, "formatters.exclusions.paths", migrate.Migrated) || !hasItem(res, "formatters.exclusions.warn-unused", migrate.Unsupported) {
		t.Errorf("formatters.exclusions is not noted: %+v", res.Items)
	}
}

func TestV1LinterExclusionsPathsExceptIsNotApplied(t *testing.T) {
	res, err := migrateConfigFile(t, "linters:\n  disable-all: true\n  enable: [gochecknoinits]\n  exclusions:\n    paths-except: [\"^a/\"]\n")
	if err != nil {
		t.Fatal(err)
	}
	if !hasItem(res, "linters.exclusions.paths-except", migrate.Unsupported) {
		t.Errorf("v1 linters.exclusions.paths-except is not listed as unsupported: %+v", res.Items)
	}
}

func TestFormatterExclusionsInvalidPathIsAnError(t *testing.T) {
	_, err := migrateConfigFile(t, "version: \"2\"\nlinters:\n  default: none\n  enable: [govet]\nformatters:\n  exclusions:\n    paths: [\"(\"]\n")
	if err == nil || !strings.Contains(err.Error(), "error in exclude rule #0: invalid path regex") {
		t.Fatalf("err = %v, want the invalid path regex error", err)
	}
}
