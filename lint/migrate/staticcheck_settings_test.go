package migrate

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func golangciConfigOf(t *testing.T, settings string) string {
	t.Helper()
	dir := t.TempDir()
	cfg := "version: \"2\"\nlinters:\n  default: none\n  enable: [staticcheck]\n  settings:\n    staticcheck:\n" + settings
	if err := os.WriteFile(filepath.Join(dir, ".golangci.yml"), []byte(cfg), 0o644); err != nil {
		t.Fatal(err)
	}
	res, ok, err := Golangci(dir, dir)
	if err != nil || !ok {
		t.Fatalf("Golangci: ok=%v err=%v", ok, err)
	}
	return res.Config
}

func TestStaticcheckIgnoresChecksWhenAllFourSettingsAreSet(t *testing.T) {
	cfg := golangciConfigOf(t, "      checks: [all, ST1016]\n      initialisms: [ACL]\n      dot-import-whitelist: [fmt]\n      http-status-code-whitelist: [\"200\"]\n")
	if strings.Contains(cfg, "ST1016") {
		t.Errorf("ST1016 enabled, but golangci-lint ignores the checks list when all four staticcheck settings are set:\n%s", cfg)
	}
}

func TestStaticcheckEmptyChecksListWithPartialSettingsRunsNoCheck(t *testing.T) {
	cfg := golangciConfigOf(t, "      checks: []\n      initialisms: [ACL]\n")
	if strings.Contains(cfg, "staticcheck") && strings.Contains(cfg, "typed:") {
		t.Errorf("staticcheck analyzers enabled, but golangci-lint runs none for checks: []:\n%s", cfg)
	}
}
