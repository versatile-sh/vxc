package migrate_test

import (
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/lint/migrate"
)

func TestModulesDownloadModeIsCarriedToTheLoadAndNotWrittenToVxc(t *testing.T) {
	res, err := migrateConfigFile(t, "version: \"2\"\nrun:\n  modules-download-mode: readonly\nlinters:\n  default: none\n  enable: [unused]\n")
	if err != nil {
		t.Fatal(err)
	}
	if res.Mod != "readonly" {
		t.Errorf("Mod = %q, want readonly", res.Mod)
	}
	if strings.Contains(res.Config, "readonly") {
		t.Errorf("vxc config writes the mode it cannot express:\n%s", res.Config)
	}
	if !hasItem(res, "run.modules-download-mode", migrate.Partial) {
		t.Errorf("run.modules-download-mode is not reported as partial: %+v", res.Items)
	}
}

func TestModulesDownloadModeAbsentLeavesModEmpty(t *testing.T) {
	res, err := migrateConfigFile(t, "version: \"2\"\nlinters:\n  default: none\n  enable: [unused]\n")
	if err != nil {
		t.Fatal(err)
	}
	if res.Mod != "" {
		t.Errorf("Mod = %q, want empty", res.Mod)
	}
}
