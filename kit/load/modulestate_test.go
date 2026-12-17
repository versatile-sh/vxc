package load_test

import (
	"maps"
	"os"
	"path/filepath"
	"testing"

	"github.com/versatile-sh/vxc/kit/load"
)

func TestTheModuleStateFollowsWhatGoReads(t *testing.T) {
	const uses = "package m\n\nimport _ \"example.com/dep\"\n"
	files := tree{
		"go.work": "go 1.22\n\nuse (\n\t./m\n\t./n\n)\n", "go.work.sum": "a\n",
		"m/go.mod": modMain + "\nreplace example.com/far => ../far\n", "m/go.sum": "a\n", "m/a.go": uses, "m/b/b.go": "package b\n",
		"n/go.mod": "module example.com/n\n\ngo 1.22\n", "n/go.sum": "a\n", "far/go.mod": "module example.com/far\n\ngo 1.22\n",
	}
	cfg := config(t, files, tree{
		"cache/download/example.com/dep/@v/v1.0.0.mod": "module example.com/dep\n", "example.com/dep@v1.0.0/go.mod": "module example.com/dep\n",
		"example.com/dep@v1.0.0/dep.go": "package dep\n", "example.com/dep@v1.0.0/sub/sub.go": "package sub\n",
	})
	root := cfg.Dir
	cfg.GOWORK, cfg.Dir = filepath.Join(root, "go.work"), filepath.Join(root, "m")
	state := func(change tree) string {
		t.Helper()
		if err := os.RemoveAll(root); err != nil {
			t.Fatal(err)
		}
		now := maps.Clone(files)
		maps.Copy(now, change)
		write(t, root, now)
		cfg.CacheDir = t.TempDir()
		res, err := load.Load(cfg, "./...")
		if err != nil {
			t.Fatal(err)
		}
		return res.ModuleState()
	}
	base := state(nil)
	if base == "" || state(nil) != base || state(tree{"m/b/b.go": "package b\n\nimport _ \"fmt\"\n"}) != base {
		t.Fatal("the state moves although nothing go reads of the module files did")
	}
	for _, change := range []tree{
		{"go.work": files["go.work"] + "\n// x\n"}, {"go.work.sum": "b\n"}, {"m/go.mod": files["m/go.mod"] + "\n// x\n"}, {"m/go.sum": "b\n"}, {"n/go.mod": files["n/go.mod"] + "\n// x\n"},
		{"n/go.sum": "b\n"}, {"far/go.mod": "module example.com/far\n"}, {"m/b/b.go": "package b\n\nimport _ \"example.com/dep/sub\"\n"}, {"m/b/b_test.go": "package b\n\nimport _ \"example.com/dep/sub\"\n"},
		{"m/b/b.go": "package b\n\nimport _ \"example.com/nosuch\"\n"},
	} {
		if state(change) == base {
			t.Errorf("the state stays after a change of %v", slicesOf(change))
		}
	}
}

func slicesOf(files tree) []string {
	var out []string
	for name := range files {
		out = append(out, name)
	}
	return out
}
