package app_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/lint/app"
)

func TestVersionWorksAsASubcommandAndAFlag(t *testing.T) {
	for _, arg := range []string{"-version", "--version", "version"} {
		var out, errOut bytes.Buffer
		if got := (app.Tool{}).Main("vxlint", []string{arg}, &out, &errOut); got != 0 || !strings.HasPrefix(out.String(), "vxlint ") {
			t.Errorf("%s: status %d, out %q, err %q; want 0 and the version", arg, got, out.String(), errOut.String())
		}
	}
}

func TestFormatterNotesStaySilentWhenNothingFormats(t *testing.T) {
	dir := t.TempDir()
	body := "version: \"2\"\nlinters:\n  default: none\n  enable: [gochecknoinits]\nformatters:\n  exclusions:\n    generated: lax\n"
	write(t, dir, map[string]string{"go.mod": "module example.com/m\n\ngo 1.24\n", "a.go": "package m\n\nfunc init() {}\n", ".golangci.yml": body})
	var out, errOut bytes.Buffer
	(app.Tool{}).Main("vxlint", []string{"-delegate=false", dir}, &out, &errOut)
	if strings.Contains(errOut.String(), "formatters.") {
		t.Errorf("a lint-only run printed a formatter note: %q", errOut.String())
	}
}
