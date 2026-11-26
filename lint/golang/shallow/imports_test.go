package shallow

import (
	"testing"
)

func TestAssumedNameFollowsGoimports(t *testing.T) {
	for path, want := range map[string]string{
		"fmt":                           "fmt",
		"gopkg.in/yaml.v3":              "yaml",
		"github.com/mattn/go-isatty":    "isatty",
		"github.com/x/y/v12":            "y",
		"v2":                            "v2",
		"x/v2":                          "x",
		"x/v-2":                         "x",
		"v":                             "v",
		"x/v2a":                         "v2a",
		"github.com/go-yaml/yaml":       "yaml",
		"github.com/foo/bar-baz":        "bar",
		"example.com/m/golang.org/x/go": "go",
		"":                              "",
	} {
		if got := AssumedName(path); got != want {
			t.Errorf("AssumedName(%q) = %q, want %q", path, got, want)
		}
	}
}

func TestImportQualifier(t *testing.T) {
	for _, tc := range []struct {
		imp  Import
		want string
		dot  bool
	}{
		{Import{Path: "gopkg.in/yaml.v3"}, "yaml", false},
		{Import{Path: "gopkg.in/yaml.v3", Name: []byte("y3")}, "y3", false},
		{Import{Path: "fmt", Name: []byte("_")}, "", false},
		{Import{Path: "fmt", Name: []byte(".")}, "", true},
	} {
		if got := tc.imp.Qualifier(); got != tc.want || tc.imp.Dot() != tc.dot {
			t.Errorf("%+v: qualifier %q dot %v, want %q %v", tc.imp, got, tc.imp.Dot(), tc.want, tc.dot)
		}
	}
}
