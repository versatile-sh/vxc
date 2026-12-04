package migrate

import (
	"slices"
	"testing"
)

func TestV1FormattersAreDelegatedAsGolangciLintMigrateEnablesThem(t *testing.T) {
	cases := []struct {
		name, golangci string
		want           []string
	}{
		{"enable-all", "linters:\n  enable-all: true\n  disable: [wsl, gci]\n", []string{"gofmt", "gofumpt", "goimports"}},
		{"enable", "linters:\n  enable: [gofumpt, errcheck]\n", []string{"gofumpt"}},
		{"preset import", "linters:\n  disable-all: true\n  presets: [import]\n", []string{"gci", "goimports"}},
		{"preset format less disable", "linters:\n  presets: [format]\n  disable: [gofmt]\n", []string{"gci", "gofumpt", "goimports"}},
		{"none", "linters:\n  enable: [errcheck]\n", nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			res, _ := migrated(t, c.golangci)
			var got []string
			for _, n := range res.Delegate {
				if slices.Contains(Formatters, n) {
					got = append(got, n)
				}
			}
			if !slices.Equal(got, c.want) {
				t.Errorf("delegated formatters %v, want %v: golangci-lint migrate 2.15.0 enables them in formatters.enable", got, c.want)
			}
			for _, n := range c.want {
				if it, ok := item(res, n); !ok || it.Status != Unsupported {
					t.Errorf("%s: item %+v, want a formatter note", n, it)
				}
			}
		})
	}
}
