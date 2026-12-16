package build_test

import (
	"bytes"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/versatile-sh/vxc/test/build"
)

var buildIDLine = regexp.MustCompile(`build id "[^"\n]*"\n`)

var likeGo = fixture{goVersion: "1.27", files: map[string]string{
	"d/d.go":      "package d\n\nimport (\n\t\"strconv\"\n\t\"unicode\"\n)\n\nfunc Upper(r rune) string { return strconv.QuoteRune(unicode.ToUpper(r)) }\n",
	"p/p.go":      "package p\n\nimport \"example.com/m/d\"\n\nvar P = d.Upper('a')\n",
	"p/p_test.go": "package p\n\nimport \"testing\"\n\nfunc TestP(t *testing.T) { t.Log(P) }\n",
}, goFiles: []string{"p.go"}, testGoFiles: []string{"p_test.go"}}

func goArchive(t *testing.T, dir, pkg string) []byte {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), "go", "list", "-export", "-f", "{{.Export}}", pkg)
	cmd.Dir = dir
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("go list -export %s: %v", pkg, err)
	}
	raw, err := os.ReadFile(strings.TrimSpace(string(out)))
	if err != nil {
		t.Fatal(err)
	}
	return members(t, raw)
}

func members(t *testing.T, raw []byte) []byte {
	t.Helper()
	var out []byte
	for rest := raw[len("!<arch>\n"):]; len(rest) > 0; {
		var size int
		for _, c := range bytes.TrimSpace(rest[48:58]) {
			size = size*10 + int(c-'0')
		}
		out = append(append(out, rest[:16]...), buildIDLine.ReplaceAll(rest[60:60+size], nil)...)
		rest = rest[60+size+size%2:]
	}
	return out
}

func TestAnArchiveOfOursEqualsTheOneGoCompiles(t *testing.T) {
	root, err := exec.CommandContext(t.Context(), "go", "env", "GOROOT").Output()
	if err != nil {
		t.Fatal(err)
	}
	for name, exported := range map[string]string{"GOROOT is not set": "", "GOROOT is set by the user": strings.TrimSpace(string(root))} {
		t.Run(name, func(t *testing.T) {
			env(t)
			t.Setenv("GOROOT", exported)
			if exported == "" {
				if err := os.Unsetenv("GOROOT"); err != nil {
					t.Fatal(err)
				}
			}
			dir, cache := setup(t, likeGo), t.TempDir()
			if _, err := scheduledBuild(t, likeGo, dir, build.NewObjects(cache, time.Now), build.Instrument{KeepDebug: true}); err != nil {
				t.Fatal(err)
			}
			var ours [][]byte
			if err := filepath.WalkDir(cache, func(path string, d fs.DirEntry, err error) error {
				if err != nil || d.IsDir() || filepath.Ext(path) != ".a" {
					return err
				}
				raw, err := os.ReadFile(path)
				ours = append(ours, members(t, raw))
				return err
			}); err != nil {
				t.Fatal(err)
			}
			for _, pkg := range []string{"unicode", "strconv", "reflect", "example.com/m/d"} {
				want, same := goArchive(t, dir, pkg), false
				for _, o := range ours {
					same = same || bytes.Equal(o, want)
				}
				if !same {
					t.Errorf("none of our %d archives holds what go's archive of %s holds", len(ours), pkg)
				}
			}
		})
	}
}
