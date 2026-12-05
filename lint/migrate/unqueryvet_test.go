package migrate

import (
	"strings"
	"testing"
)

func TestUnqueryvetRunsWithoutTypesWhenNoOtherEnabledLinterLoadsThem(t *testing.T) {
	for _, tc := range []struct {
		name, config string
		syntax       bool
	}{
		{"alone", "version: \"2\"\nlinters:\n  default: none\n  enable: [unqueryvet]\n", true},
		{"with a syntax linter", "version: \"2\"\nlinters:\n  default: none\n  enable: [unqueryvet, lll, wsl]\n", true},
		{"with a formatter", "version: \"2\"\nlinters:\n  default: none\n  enable: [unqueryvet]\nformatters:\n  enable: [gofmt]\n", true},
		{"with settings", "version: \"2\"\nlinters:\n  default: none\n  enable: [unqueryvet]\n  settings:\n    unqueryvet:\n      check-n1: true\n", true},
		{"with errcheck", "version: \"2\"\nlinters:\n  default: none\n  enable: [unqueryvet, errcheck]\n", false},
		{"with wsl_v5", "version: \"2\"\nlinters:\n  default: none\n  enable: [unqueryvet, wsl_v5]\n", false},
		{"with the standard set", "version: \"2\"\nlinters:\n  enable: [unqueryvet]\n", false},
		{"with the standard set disabled", "version: \"2\"\nlinters:\n  enable: [unqueryvet]\n  disable: [errcheck, govet, ineffassign, staticcheck, unused]\n", true},
		{"with an unknown linter", "version: \"2\"\nlinters:\n  default: none\n  enable: [unqueryvet, myplugin]\n", false},
		{"with default all", "version: \"2\"\nlinters:\n  default: all\n", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			res, err := golangciIn(t, tc.config)
			if err != nil {
				t.Fatal(err)
			}
			if got := strings.Contains(res.Config, "vxc-types-info: false"); got != tc.syntax {
				t.Fatalf("vxc-types-info: false written = %t, want %t:\n%s", got, tc.syntax, res.Config)
			}
		})
	}
}
