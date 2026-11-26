package host_test

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"golang.org/x/mod/modfile"
	"golang.org/x/mod/semver"
)

var copyleft = regexp.MustCompile(`(?i)mozilla public license|gnu (affero |lesser |library )?general public license`)

var denied = []string{
	"github.com/hashicorp/go-immutable-radix/v2",
	"github.com/hashicorp/go-version",
	"github.com/hashicorp/golang-lru/v2",
	"github.com/hashicorp/hcl",
	"github.com/ldez/structtags",
	"go-simpler.org/",
}

// TestShippedBinariesLinkNeitherMPLNorGPL resolves every main package as a dependent build does: no go.work and no
// replace of the workspace modules' go.mod files, only their requirements.
func TestShippedBinariesLinkNeitherMPLNorGPL(t *testing.T) {
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	mods, reqs, sums := workspaceModules(t, root)
	probe := t.TempDir()
	var gomod strings.Builder
	gomod.WriteString("module licenceprobe\n\ngo 1.27.3\n")
	for path, dir := range mods {
		gomod.WriteString("\nrequire " + path + " v0.0.0\nreplace " + path + " => " + dir + "\n")
	}
	for path, version := range reqs {
		gomod.WriteString("require " + path + " " + version + "\n")
	}
	write(t, filepath.Join(probe, "go.mod"), gomod.String())
	write(t, filepath.Join(probe, "go.sum"), sums)
	var patterns []string
	for path := range mods {
		patterns = append(patterns, path+"/...")
	}
	mains := strings.Fields(goList(t, probe, append([]string{"-f", `{{if eq .Name "main"}}{{.ImportPath}}{{end}}`}, patterns...)...))
	if len(mains) == 0 {
		t.Fatal("go list found no main package in the workspace modules")
	}
	out := goList(t, probe, append([]string{"-deps", "-f", "{{with .Module}}{{.Path}}\t{{.Dir}}{{end}}"}, mains...)...)
	seen := map[string]bool{}
	for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
		path, dir, ok := strings.Cut(line, "\t")
		if !ok || seen[path] || mods[path] != "" {
			continue
		}
		seen[path] = true
		for _, d := range denied {
			if path == d || strings.HasSuffix(d, "/") && strings.HasPrefix(path, d) {
				t.Errorf("%s is linked into a shipped binary and is on the copyleft deny list", path)
			}
		}
		files, _ := filepath.Glob(filepath.Join(dir, "*"))
		for _, f := range files {
			base := strings.ToUpper(filepath.Base(f))
			if !strings.HasPrefix(base, "LICEN") && !strings.HasPrefix(base, "COPYING") {
				continue
			}
			if text, err := os.ReadFile(f); err == nil && copyleft.Match(text) {
				t.Errorf("%s is linked into a shipped binary and %s names an MPL or GPL licence", path, filepath.Base(f))
			}
		}
	}
	if len(seen) == 0 {
		t.Fatal("go list reported no linked module")
	}
}

func workspaceModules(t *testing.T, root string) (map[string]string, map[string]string, string) {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(root, "go.work"))
	if err != nil {
		t.Fatal(err)
	}
	work, err := modfile.ParseWork("go.work", data, nil)
	if err != nil {
		t.Fatal(err)
	}
	mods, reqs := map[string]string{}, map[string]string{}
	var sums strings.Builder
	for _, u := range work.Use {
		dir := filepath.Join(root, u.Path)
		data, err := os.ReadFile(filepath.Join(dir, "go.mod"))
		if err != nil {
			t.Fatal(err)
		}
		f, err := modfile.Parse("go.mod", data, nil)
		if err != nil {
			t.Fatal(err)
		}
		mods[f.Module.Mod.Path] = dir
		for _, r := range f.Require {
			if semver.Compare(r.Mod.Version, reqs[r.Mod.Path]) > 0 {
				reqs[r.Mod.Path] = r.Mod.Version
			}
		}
		if s, err := os.ReadFile(filepath.Join(dir, "go.sum")); err == nil {
			sums.Write(s)
		}
	}
	if s, err := os.ReadFile(filepath.Join(root, "go.work.sum")); err == nil {
		sums.Write(s)
	}
	for path := range mods {
		delete(reqs, path)
	}
	return mods, reqs, sums.String()
}

func goList(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("go", append([]string{"list"}, args...)...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOWORK=off", "GOFLAGS=-mod=mod")
	out, err := cmd.Output()
	if err != nil {
		var ee *exec.ExitError
		if errors.As(err, &ee) {
			t.Fatalf("go list %v: %v\n%s", args, err, ee.Stderr)
		}
		t.Fatalf("go list %v: %v", args, err)
	}
	return string(out)
}

func write(t *testing.T, path, text string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
}
