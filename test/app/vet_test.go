package app

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

func TestVetFlag(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, ".vxlint.yml"), []byte("typed: [govet]\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		mode  string
		flags []string
		want  []string
	}{
		{"on", []string{"-short"}, []string{"-short"}},
		{"off", []string{"-short"}, []string{"-vet=off", "-short"}},
		{"auto", nil, []string{"-vet=atomic,bools,buildtag,directive,ifaceassert,nilfunc,slog,stdversion,stringintconv,tests"}},
		{"off", []string{"-vet=all"}, []string{"-vet=all"}},
	}
	for _, tc := range cases {
		if got := vetFlag(tc.mode, root, tc.flags); !slices.Equal(got, tc.want) {
			t.Errorf("%s %q: got %q, want %q", tc.mode, tc.flags, got, tc.want)
		}
	}
	if got := vetFlag("auto", t.TempDir(), nil); got != nil {
		t.Errorf("auto without .vxlint.yml: got %q, want go test's default", got)
	}
}

func TestVetListIsGoTestDefault(t *testing.T) {
	root, err := exec.Command("go", "env", "GOROOT").Output()
	if err != nil {
		t.Fatal(err)
	}
	src, err := os.ReadFile(filepath.Join(strings.TrimSpace(string(root)), "src", "cmd", "go", "internal", "test", "test.go"))
	if testing.Short() || err != nil {
		t.Skip("toolchain without cmd/go source:", err)
	}
	_, block, _ := strings.Cut(string(src), "var defaultVetFlags = []string{")
	block, _, _ = strings.Cut(block, "\n}")
	var want []string
	for _, m := range regexp.MustCompile(`(?m)^\s*"-([a-z]+)",`).FindAllStringSubmatch(block, -1) {
		want = append(want, m[1])
	}
	if len(want) == 0 || !slices.Equal(goTestVet, want) {
		t.Fatalf("vet analyzers %q, go test's default %q", goTestVet, want)
	}
}
