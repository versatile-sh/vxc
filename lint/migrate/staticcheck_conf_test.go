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
