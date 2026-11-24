package app_test

import (
	"os/exec"
	"strings"
	"testing"
)

func TestGolangciReadThrough(t *testing.T) {
	cases := []struct {
		name, config, want, warn string
	}{
		{"only its linters run", "version: \"2\"\nlinters:\n  default: none\n  enable: [gochecknoinits]\n", "init.go:3:1:", ""},
		{"nothing mapped runs no rule", "version: \"2\"\nlinters:\n  default: none\n  enable: [whitespace]\n", "", "delegated to golangci-lint: whitespace"},
		{"a missing linter is named", "version: \"2\"\nlinters:\n  default: none\n  enable: [dogsled, gochecknoinits]\n", "init.go:3:1:", "delegated to golangci-lint: dogsled"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := module(t)
			write(t, dir, map[string]string{".golangci.yml": c.config, "init.go": "package m\n\nfunc init() {}\n"})
			out, errOut, err := lintIn(dir, "-delegate=false")
			if failed(err) {
				t.Fatalf("%v: %s", err, errOut)
			}
			if c.want == "" && out != "" || !strings.Contains(out, c.want) {
				t.Fatalf("stdout %q, want %q", out, c.want)
			}
			if strings.Contains(out, "doc-comment") {
				t.Fatalf("a rule the config does not enable ran: %q", out)
			}
			if c.warn != "" && !strings.Contains(errOut, c.warn) {
				t.Fatalf("stderr %q, want %q", errOut, c.warn)
			}
		})
	}
}

func TestGolangciDelegation(t *testing.T) {
	if _, err := exec.LookPath("golangci-lint"); testing.Short() || err != nil {
		t.Skip("golangci-lint is not installed")
	}
	dir := module(t)
	write(t, dir, map[string]string{
		".golangci.yml": "version: \"2\"\nlinters:\n  default: none\n  enable: [gochecknoinits, whitespace]\n",
		"init.go":       "package m\n\nfunc init() {}\n",
		"space.go":      "package m\n\nfunc f() {\n\n\t_ = 1\n}\n\nvar _ = f\n",
	})
	out, errOut, err := lintIn(dir)
	if failed(err) {
		t.Fatalf("%v: %s", err, errOut)
	}
	for _, want := range []string{"init.go:3:1:", "unnecessary leading newline"} {
		if !strings.Contains(out, want) {
			t.Fatalf("stdout %q, want %q", out, want)
		}
	}
}

func TestGolangciNotReadWithExplicitRules(t *testing.T) {
	dir := module(t)
	write(t, dir, map[string]string{
		".golangci.yml": "version: \"2\"\nlinters:\n  default: none\n  enable: [whitespace]\n",
		"init.go":       "package m\n\nfunc init() {}\n",
	})
	out, errOut, err := lintIn(dir, "-rules", "no-init")
	if failed(err) {
		t.Fatalf("%v: %s", err, errOut)
	}
	if !strings.Contains(out, "init.go:3:1:") || strings.Contains(errOut, "not covered") {
		t.Fatalf("stdout %q stderr %q: -rules must not read the .golangci.yml", out, errOut)
	}
}

func TestGolangciFormattersAndV1Delegated(t *testing.T) {
	if _, err := exec.LookPath("golangci-lint"); testing.Short() || err != nil {
		t.Skip("golangci-lint is not installed")
	}
	cases := []struct{ name, config, want string }{
		{"v2 formatters", "version: \"2\"\nlinters:\n  default: none\nformatters:\n  enable: [gofmt]\n", "File is not properly formatted"},
		{"v1 config", "linters:\n  disable-all: true\n  enable: [whitespace]\n", "unnecessary leading newline"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := module(t)
			write(t, dir, map[string]string{".golangci.yml": c.config, "space.go": "package m\n\nfunc f() {\n\n    _ = 1\n}\n\nvar _ = f\n"})
			out, errOut, err := lintIn(dir)
			if failed(err) {
				t.Fatalf("%v: %s", err, errOut)
			}
			if !strings.Contains(out, c.want) {
				t.Fatalf("stdout %q, want %q; stderr %s", out, c.want, errOut)
			}
		})
	}
}

func TestGolangciReadThroughCapsSameMessagesAndReadsBuildTags(t *testing.T) {
	files := map[string]string{"tagged.go": "//go:build special\n\npackage m\n\nfunc init() {}\n"}
	for _, n := range []string{"a", "b", "c", "d", "e"} {
		files[n+".go"] = "package m\n\nfunc init() {}\n"
	}
	cases := []struct {
		name, extra string
		want        int
	}{
		{"the default cap is three", "", 3},
		{"zero lifts the cap", "issues:\n  max-same-issues: 0\n", 5},
		{"a limit of two", "issues:\n  max-same-issues: 2\n", 2},
		{"build tags add the tagged file", "issues:\n  max-same-issues: 0\nrun:\n  build-tags: [special]\n", 6},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := module(t)
			write(t, dir, files)
			write(t, dir, map[string]string{".golangci.yml": "version: \"2\"\nlinters:\n  default: none\n  enable: [gochecknoinits]\n" + c.extra})
			out, errOut, err := lintIn(dir, "-delegate=false")
			if failed(err) {
				t.Fatalf("%v: %s", err, errOut)
			}
			if got := strings.Count(out, "init"); got != c.want {
				t.Fatalf("%d findings, want %d:\n%s", got, c.want, out)
			}
		})
	}
}

func TestADirectoryMayBeGivenAsAGoPackagePattern(t *testing.T) {
	dir := module(t)
	write(t, dir, map[string]string{".golangci.yml": "version: \"2\"\nlinters:\n  default: none\n  enable: [gochecknoinits]\n", "init.go": "package m\n\nfunc init() {}\n"})
	t.Chdir(dir)
	var want string
	for _, arg := range []string{".", "./...", "..."} {
		out, errOut, err := lintIn(arg, "-delegate=false")
		if failed(err) {
			t.Fatalf("%s: %v: %s", arg, err, errOut)
		}
		if want == "" {
			want = out
		}
		if out == "" || out != want {
			t.Errorf("%s: stdout %q, want %q", arg, out, want)
		}
	}
	plain, _, _ := lintIn(dir, "-delegate=false")
	dots, _, _ := lintIn(dir+"/...", "-delegate=false")
	if plain == "" || plain != dots {
		t.Errorf("dir/... gave %q, want %q", dots, plain)
	}
}
