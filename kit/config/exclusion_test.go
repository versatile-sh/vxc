package config_test

import (
	"testing"

	"github.com/versatile-sh/vxc/kit/config"
)

func TestExclusionsMatchLikeGolangciLintRules(t *testing.T) {
	const src = "\tos.Remove(\"x\")"
	cases := []struct {
		name, yaml string
		want       bool
	}{
		{"linter and path", "linters: [errcheck]\npath: _test\\.go", true},
		{"another linter", "linters: [govet]\npath: _test\\.go", false},
		{"no linters names every linter", "path: _test\\.go", true},
		{"path misses", "linters: [errcheck]\npath: ^sub/", false},
		{"path-except keeps the matching file", "linters: [errcheck]\npath-except: _test\\.go", false},
		{"path-except drops the others", "linters: [errcheck]\npath-except: ^sub/", true},
		{"path-except alone keeps the matching file", "path-except: _test\\.go", false},
		{"path-except alone drops the others", "path-except: ^sub/", true},
		{"text", "linters: [errcheck]\ntext: not checked", true},
		{"text is case sensitive", "linters: [errcheck]\ntext: NOT CHECKED", false},
		{"source", "linters: [errcheck]\nsource: os\\.Remove", true},
		{"source anchored at the line start", "linters: [errcheck]\nsource: ^\\tos", true},
		{"source is case sensitive", "linters: [errcheck]\nsource: OS", false},
		{"every field must match", "linters: [errcheck]\npath: _test\\.go\ntext: zzz", false},
		{"linter names are case sensitive", "linters: [ErrCheck]\npath: _test\\.go", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			cfg, err := config.Parse("t.yml", []byte("exclusions:\n  - "+indent(c.yaml)+"\n"), layered)
			if err != nil {
				t.Fatal(err)
			}
			got := cfg.Excluding("errcheck", "a_test.go", "Error return value is not checked", func() string { return src })
			if got != c.want {
				t.Fatalf("Excluding = %v, want %v", got, c.want)
			}
		})
	}
}

func TestExclusionsAreMergedAndKeyed(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "base.yml", "exclusions:\n  - linters: [errcheck]\n    path: a\n")
	c, err := config.Parse(dir+"/root.yml", []byte("extends: [base.yml]\nexclusions:\n  - linters: [govet]\n    text: b\n"), layered)
	if err != nil {
		t.Fatal(err)
	}
	if len(c.Exclusions) != 2 || c.WantsSource() {
		t.Fatalf("exclusions %+v", c.Exclusions)
	}
	if k := c.ExclusionsKey(); k == "" || k == (*config.Config[listOptions])(nil).ExclusionsKey() {
		t.Fatalf("key %q", k)
	}
	if _, err := config.Parse("t.yml", []byte("exclusions:\n  - path: (\n"), layered); err == nil {
		t.Fatal("a path that does not compile was accepted")
	}
}

func indent(s string) string {
	out := ""
	for i, r := range s {
		out += string(r)
		if r == '\n' && i+1 < len(s) {
			out += "    "
		}
	}
	return out
}
