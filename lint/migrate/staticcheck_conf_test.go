package migrate

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestChecksOnlyGolangciStaticcheckBlockStillIgnoresStaticcheckConf(t *testing.T) {
	dir := t.TempDir()
	cfg := "version: \"2\"\nlinters:\n  default: none\n  enable: [staticcheck]\n  settings:\n    staticcheck:\n      checks: [\"SA*\"]\n"
	if err := os.WriteFile(filepath.Join(dir, ".golangci.yml"), []byte(cfg), 0o644); err != nil {
		t.Fatal(err)
	}
	res, ok, err := Golangci(dir, dir)
	if err != nil || !ok {
		t.Fatalf("Golangci: ok=%v err=%v", ok, err)
	}
	if !strings.Contains(res.Config, "typed-options:\n  staticcheck: {}\n") {
		t.Errorf("config lacks an explicit staticcheck key, so vxlint would read staticcheck.conf:\n%s", res.Config)
	}
}

func TestStaticcheckConfNeverTurnsOnTheHouseDocCommentRule(t *testing.T) {
	dir := t.TempDir()
	files := map[string]string{
		"go.mod":           "module example.com/s\n\ngo 1.27\n",
		".golangci.yml":    "version: \"2\"\nlinters:\n  default: none\n  enable: [revive]\n  settings:\n    revive:\n      rules:\n        - name: errorf\n",
		"staticcheck.conf": "checks = [\"SA*\", \"ST1000\", \"ST1020\", \"ST1021\", \"ST1022\"]\n",
	}
	for name, body := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	res, err := Migrate(dir, dir)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(res.Config, "  doc-comment: \"off\"\n") {
		t.Errorf("staticcheck.conf turned doc-comment on:\n%s", res.Config)
	}
	for _, it := range res.Items {
		if it.Linter == "staticcheck" && it.Status != Unsupported {
			t.Errorf("staticcheck item %+v, want it reported as not migrated", it)
		}
	}
}
