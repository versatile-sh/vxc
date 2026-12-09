package app_test

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/lint/app"
	"github.com/versatile-sh/vxc/lint/app/internal/vxlinttest"
)

func TestDelegatedConfigPathResolvesFromTheLinterWorkingDirectory(t *testing.T) {
	bin := t.TempDir()
	script := "#!/bin/sh\n" +
		"if [ \"$1\" = --version ]; then echo 'golangci-lint has version 2.15.0 built with go1.26'; exit 0; fi\n" +
		"if [ ! -f \"$3\" ]; then echo \"can't read viper config: $3\" >&2; exit 7; fi\n" +
		"echo '{\"Issues\":[]}'\n"
	if err := os.WriteFile(filepath.Join(bin, "golangci-lint"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin)
	dir := module(t)
	vxlinttest.Write(t, dir, map[string]string{
		".golangci.yml":  "version: \"2\"\nlinters:\n  default: none\n  enable: [customlint]\n  settings:\n    custom:\n      customlint:\n        type: module\n",
		"sub/sub.go":     "package sub\n",
		"sub/sub_two.go": "package sub\n",
	})
	t.Chdir(dir)
	var out, errOut bytes.Buffer
	err := app.Tool{}.Lint([]string{"-no-cache", "-config", ".golangci.yml", "./sub/..."}, &out, &errOut)
	if strings.Contains(errOut.String(), "can't read viper config") || vxlinttest.Failed(err) {
		t.Fatalf("%v: %s", err, errOut.String())
	}
}
