package load

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/versatile-sh/vxc/kit/cache"
)

// ModuleState is a digest of what go's opinion of the module files of a load depends on, besides its version and settings: their bytes, the packages that
// failed, and for each package from outside the main modules the module it comes from and whether a main module imports it.
func (r *Result) ModuleState() string {
	l := r.loader
	if l == nil || l.asked == nil {
		return ""
	}
	h := sha256.New()
	files := l.moduleFiles()
	for _, name := range slices.Sorted(maps.Keys(files)) {
		fmt.Fprintf(h, "%s %x\x00", name, files[name])
	}
	for _, line := range l.outside() {
		fmt.Fprintf(h, "%s\x00", line)
	}
	fmt.Fprintf(h, "failed %q", r.Failed())
	return hex.EncodeToString(h.Sum(nil))
}

// Failed returns the import paths, sorted and without the name of a test variant, of the packages that carry an error.
func (r *Result) Failed() []string {
	var out []string
	for _, p := range r.Packages {
		if p.Err != nil {
			path, _, _ := strings.Cut(p.ImportPath, " [")
			out = append(out, strings.TrimSuffix(path, ".test"))
		}
	}
	slices.Sort(out)
	return slices.Compact(out)
}

func (l *loader) moduleFiles() map[string]cache.Hash {
	l.asked.mu.Lock()
	files := maps.Clone(l.asked.files)
	l.asked.mu.Unlock()
	var more []string
	for _, main := range l.mods.mains {
		more = append(more, filepath.Join(main.Dir, "go.sum"))
	}
	for _, dir := range l.mods.replaced {
		more = append(more, filepath.Join(dir, "go.mod"))
	}
	if l.mods.workspace {
		more = append(more, l.mods.workFile+".sum")
	}
	for _, name := range more {
		files[name] = contentSum(os.ReadFile(filepath.Clean(name)))
	}
	return files
}

func (l *loader) outside() []string {
	wanted := map[*Package]bool{}
	for _, p := range l.pkgs {
		if p.root {
			wanted[p] = true
		}
		if p.Module != nil && p.Module.Main {
			for _, q := range slices.Concat(p.Imported, p.testDirect, p.xtestDirect) {
				wanted[q] = true
			}
		}
	}
	var out []string
	for _, p := range l.pkgs {
		switch {
		case p.Standard || p.Module != nil && p.Module.Main:
		case p.Module == nil:
			out = append(out, fmt.Sprintf("%s from %s %t", p.ImportPath, p.Dir, wanted[p]))
		default:
			out = append(out, fmt.Sprintf("%s from %s@%s %t", p.ImportPath, p.Module.Path, p.Module.Version, wanted[p]))
		}
	}
	slices.Sort(out)
	return out
}
