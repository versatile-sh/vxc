package app

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/versatile-sh/vxc/kit/load"
)

func TestPackagesFollowThePatternOrderGoTestPrints(t *testing.T) {
	dir := t.TempDir()
	pkg := func(path, rel string) *load.Package {
		return &load.Package{ImportPath: path, Dir: filepath.Join(dir, rel)}
	}
	cmd, f, g, sub := pkg("example.com/m/cmd", "cmd"), pkg("example.com/m/f", "f"), pkg("example.com/m/g", "g"), pkg("example.com/m/g/sub", "g/sub")
	sorted := []*load.Package{cmd, f, g, sub}
	rows := []struct {
		patterns []string
		want     []*load.Package
	}{
		{[]string{"./..."}, sorted},
		{[]string{"./f", "./cmd"}, []*load.Package{f, cmd, g, sub}},
		{[]string{"./g/...", "./f", "./cmd"}, []*load.Package{g, sub, f, cmd}},
		{[]string{"example.com/m/f", "./..."}, []*load.Package{f, cmd, g, sub}},
		{[]string{"example.com/m/g/...", "example.com/m/cmd", "./f"}, []*load.Package{g, sub, cmd, f}},
		{[]string{filepath.Join(dir, "f"), "./cmd"}, []*load.Package{f, cmd, g, sub}},
	}
	for _, r := range rows {
		got := inPatternOrder(sorted, r.patterns, dir)
		if !slices.Equal(got, r.want) {
			var names []string
			for _, p := range got {
				names = append(names, p.ImportPath)
			}
			t.Errorf("%q: got %q", r.patterns, names)
		}
	}
}
