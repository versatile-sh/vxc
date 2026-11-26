package typedhost_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/lint/app/typedhost"
	"github.com/versatile-sh/vxc/lint/typedapi"
)

const embeddedPathSource = `package a

const X = "duplicated-value"
const Y = "duplicated-value"

func F(a []int) int {
	s := 0
	for _, v := range a {
		if v > 1 {
			s += v * 2
		} else {
			s -= v * 3
		}
		if v > 5 {
			s += v * 2
		} else {
			s -= v * 3
		}
	}
	return s
}

func G(a []int) int {
	s := 0
	for _, v := range a {
		if v > 1 {
			s += v * 2
		} else {
			s -= v * 3
		}
		if v > 5 {
			s += v * 2
		} else {
			s -= v * 3
		}
	}
	return s
}
`

func TestDuplicateMessagesNameTheOtherCopyRelativeToTheCallersDirectory(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "sub", "a"), 0o755); err != nil {
		t.Fatal(err)
	}
	for name, body := range map[string]string{"go.mod": "module ex\n\ngo 1.24\n", "sub/a/a.go": embeddedPathSource} {
		if err := os.WriteFile(filepath.Join(root, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	t.Chdir(root)
	settings := map[string]map[string]any{
		"dupl":    {"threshold": 20},
		"goconst": {"find-duplicates": true, "min-occurrences": 2},
	}
	for caller, want := range map[string][2]string{
		".":     {"`sub/a/a.go:23-38`", "at sub/a/a.go:3:7"},
		"sub":   {"`a/a.go:23-38`", "at a/a.go:3:7"},
		"sub/a": {"`a.go:23-38`", "at a.go:3:7"},
	} {
		out, err := typedhost.Host{}.Run(t.Context(), typedapi.Request{Root: root, Cwd: filepath.Join(root, caller), Names: []string{"dupl", "goconst"}, Settings: settings, Loader: "go-list", NoCache: true})
		if err != nil {
			t.Fatal(err)
		}
		var all []string
		for _, f := range out.Findings {
			all = append(all, f.Message)
		}
		joined := strings.Join(all, "\n")
		for _, w := range want {
			if !strings.Contains(joined, w) {
				t.Errorf("from %s: no message contains %q in\n%s", caller, w, joined)
			}
		}
	}
}
