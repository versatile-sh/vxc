package host_test

import (
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"golang.org/x/mod/modfile"
	"golang.org/x/mod/module"
	"golang.org/x/mod/semver"
)

var copyleft = regexp.MustCompile(`(?i)mozilla public license|gnu (affero |lesser |library )?general public license`)

var denied = []string{
	"github.com/hashicorp/go-immutable-radix/v2",
	"github.com/hashicorp/go-version",
	"github.com/hashicorp/golang-lru",
	"github.com/hashicorp/golang-lru/v2",
	"github.com/hashicorp/hcl",
	"github.com/go-sql-driver/mysql",
	"github.com/ldez/structtags",
	"github.com/mozilla/tls-observatory",
	"go-simpler.org/",
}

func isDenied(path string) bool {
	for _, d := range denied {
		if path == d || strings.HasSuffix(d, "/") && strings.HasPrefix(path, d) {
			return true
		}
	}
	return false
}

// TestModuleFilesNameNoCopyleftModule fails when a go.mod, go.sum or go.work.sum line names a denied module or one whose
// own go.mod, read from the module cache, requires one; deeper edges are not loaded by a pruned module graph.
func TestModuleFilesNameNoCopyleftModule(t *testing.T) {
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	cache := strings.TrimSpace(goEnv(t, "GOMODCACHE"))
	named, local := moduleFileEntries(t, root)
	if len(named) == 0 {
		t.Fatal("no module line found in the module files")
	}
	r := reacher{cache: cache, local: local, memo: map[module.Version]string{}}
	for _, e := range named {
		if isDenied(e.mod.Path) {
			t.Errorf("%s names %s, which is on the copyleft deny list", e.file, e.mod.Path)
			continue
		}
		via, err := r.reaches(e.mod)
		if err != nil && (e.required || !errors.Is(err, errNotCached)) {
			t.Errorf("%s names %s: %v", e.file, e.mod, err)
		} else if via != "" {
			t.Errorf("%s names %s, whose requirement graph reaches %s on the copyleft deny list", e.file, e.mod, via)
		}
	}
}

// TestGoSumModulesCarryNoCopyleftLicence fails when the licence file of any module a go.sum holds a zip hash for, found
// in the module cache, names an MPL, GPL, LGPL or AGPL licence, whether or not a binary links the module.
func TestGoSumModulesCarryNoCopyleftLicence(t *testing.T) {
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	cache := strings.TrimSpace(goEnv(t, "GOMODCACHE"))
	named, _ := moduleFileEntries(t, root)
	checked := map[module.Version]bool{}
	cached := 0
	for _, e := range named {
		if !strings.HasSuffix(e.file, "go.sum") || checked[e.mod] {
			continue
		}
		checked[e.mod] = true
		escPath, err := module.EscapePath(e.mod.Path)
		if err != nil {
			continue
		}
		escVersion, err := module.EscapeVersion(e.mod.Version)
		if err != nil {
			continue
		}
		files, _ := filepath.Glob(filepath.Join(cache, escPath+"@"+escVersion, "*"))
		if len(files) > 0 {
			cached++
		}
		for _, f := range files {
			base := strings.ToUpper(filepath.Base(f))
			if !strings.HasPrefix(base, "LICEN") && !strings.HasPrefix(base, "COPYING") {
				continue
			}
			if text, err := os.ReadFile(f); err == nil && copyleft.Match(text) {
				t.Errorf("%s names %s and %s names an MPL or GPL licence", e.file, e.mod, filepath.Base(f))
			}
		}
	}
	if len(checked) == 0 {
		t.Fatal("no go.sum line found")
	}
	if cached*10 < len(checked)*9 {
		t.Fatalf("only %d of %d go.sum modules are in the module cache; run go mod download first", cached, len(checked))
	}
}

type entry struct {
	file     string
	mod      module.Version
	required bool
}

var errNotCached = errors.New("its go.mod is not in the module cache, so its requirement graph cannot be checked")

func moduleFileEntries(t *testing.T, root string) ([]entry, map[string]bool) {
	t.Helper()
	var named []entry
	local := map[string]bool{}
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		name := d.Name()
		if d.IsDir() {
			if name == "testdata" || name == "node_modules" || strings.HasPrefix(name, ".") && path != root {
				return filepath.SkipDir
			}
			return nil
		}
		rel, _ := filepath.Rel(root, path)
		switch name {
		case "go.mod":
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			f, err := modfile.Parse(path, data, nil)
			if err != nil {
				return err
			}
			local[f.Module.Mod.Path] = true
			for _, r := range f.Require {
				named = append(named, entry{rel, r.Mod, true})
			}
			for _, r := range f.Replace {
				named = append(named, entry{rel, r.Old, false}, entry{rel, r.New, false})
			}
		case "go.sum", "go.work.sum":
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			for _, line := range strings.Split(string(data), "\n") {
				if fields := strings.Fields(line); len(fields) >= 2 {
					named = append(named, entry{rel, module.Version{Path: fields[0], Version: strings.TrimSuffix(fields[1], "/go.mod")}, false})
				}
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return named, local
}

type reacher struct {
	cache string
	local map[string]bool
	memo  map[module.Version]string
}

func (r *reacher) reaches(m module.Version) (string, error) {
	if isDenied(m.Path) {
		return m.Path, nil
	}
	if m.Version == "" || r.local[m.Path] {
		return "", nil
	}
	if via, ok := r.memo[m]; ok {
		return via, nil
	}
	path, err := module.EscapePath(m.Path)
	if err != nil {
		return "", err
	}
	version, err := module.EscapeVersion(m.Version)
	if err != nil {
		return "", err
	}
	modPath := filepath.Join(r.cache, "cache", "download", path, "@v", version+".mod")
	data, err := os.ReadFile(modPath)
	if err != nil {
		return "", errNotCached
	}
	f, err := modfile.ParseLax(modPath, data, nil)
	if err != nil {
		return "", err
	}
	r.memo[m] = ""
	for _, req := range f.Require {
		if isDenied(req.Mod.Path) {
			r.memo[m] = req.Mod.Path
			return req.Mod.Path, nil
		}
	}
	return "", nil
}

func goEnv(t *testing.T, name string) string {
	t.Helper()
	out, err := exec.Command("go", "env", name).Output()
	if err != nil {
		t.Fatalf("go env %s: %v", name, err)
	}
	return string(out)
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
		if isDenied(path) {
			t.Errorf("%s is linked into a shipped binary and is on the copyleft deny list", path)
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
