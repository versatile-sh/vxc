package load_test

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/versatile-sh/vxc/kit/load"
)

var workshop = tree{
	"go.mod":              "module example.com/m\n\ngo 1.22\n\nrequire (\n\texample.com/dep v1.0.0\n\texample.com/near v0.0.0\n)\n\nreplace example.com/near => ./near\n",
	"a/a.go":              "package a\n\nimport (\n\t_ \"embed\"\n\n\t_ \"example.com/dep\"\n\t_ \"example.com/near\"\n)\n\n//go:embed data/*.txt\nvar D string\n",
	"a/data/one.txt":      "1",
	"a/a_test.go":         "package a\n\nimport _ \"testing\"\n",
	"a/x_test.go":         "package a_test\n\nimport (\n\t_ \"testing\"\n\n\t_ \"example.com/m/a\"\n\t_ \"example.com/m/b\"\n)\n",
	"b/b.go":              "package b\n\nimport _ \"example.com/m/a\"\n",
	"b/b_test.go":         "package b\n\nimport _ \"os/exec\"\n",
	"cmd/main.go":         "package main\n\nimport _ \"example.com/m/b\"\n\nfunc main() {}\n",
	"docs/readme.md":      "x",
	"near/go.mod":         "module example.com/near\n\ngo 1.21\n",
	"near/near.go":        "package near\n",
	"testdata/ignored.go": "package bad\n",
}

func shop(t *testing.T) load.Config {
	t.Helper()
	cfg := config(t, workshop, depCache)
	cfg.GoVersion, cfg.CacheDir = "go1.27.3", t.TempDir()
	backdate(t, cfg.Dir)
	return cfg
}

func TestALoadSaysWhichPackagesItWouldNowLoadOtherwise(t *testing.T) {
	all := []string{"example.com/m/a", "example.com/m/b", "example.com/near"}
	for name, c := range map[string]struct {
		change tree
		remove string
		want   []string
	}{
		"nothing":                                {},
		"another function body":                  {change: tree{"b/b.go": "package b\n\nimport _ \"example.com/m/a\"\n\nvar N = 1\n"}},
		"a new Go file":                          {change: tree{"b/x.go": "package b\n"}, want: []string{"example.com/m/b"}},
		"a new test file":                        {change: tree{"b/x_test.go": "package b\n"}, want: []string{"example.com/m/b"}},
		"a file that is gone":                    {remove: "a/a_test.go", want: []string{"example.com/m/a"}},
		"another import":                         {change: tree{"b/b.go": "package b\n\nimport _ \"os\"\n"}, want: []string{"example.com/m/b"}},
		"a build constraint is added":            {change: tree{"near/near.go": "//go:build ignore\n\npackage near\n"}, want: []string{"example.com/near"}},
		"another embed pattern":                  {change: tree{"a/a.go": "package a\n\nimport (\n\t_ \"embed\"\n\n\t_ \"example.com/dep\"\n\t_ \"example.com/near\"\n)\n\n//go:embed data/one.txt\nvar D string\n"}, want: []string{"example.com/m/a"}},
		"a new embedded file":                    {change: tree{"a/data/two.txt": "2"}, want: []string{"example.com/m/a"}},
		"an embedded file is written":            {change: tree{"a/data/one.txt": "3"}},
		"go.mod":                                 {change: tree{"go.mod": workshop["go.mod"] + "\n// x\n"}, want: all},
		"go.sum, which this load has no use for": {change: tree{"go.sum": "example.com/x v1.0.0 h1:x\n"}},
		"b becomes a module":                     {change: tree{"b/go.mod": "module example.com/m/b\n"}, want: all},
		"a package beside them":                  {change: tree{"other/o.go": "package other\n"}},
	} {
		t.Run(name, func(t *testing.T) {
			cfg := shop(t)
			res, err := load.Load(cfg, "./...")
			if err != nil {
				t.Fatal(err)
			}
			var pkgs []*load.Package
			for _, p := range res.Packages {
				if slices.Contains(all, p.ImportPath) {
					pkgs = append(pkgs, p)
				}
			}
			if len(pkgs) != len(all) {
				t.Fatalf("%d packages, want %d", len(pkgs), len(all))
			}
			write(t, cfg.Dir, c.change)
			if c.remove != "" {
				if err := os.Remove(filepath.Join(cfg.Dir, c.remove)); err != nil {
					t.Fatal(err)
				}
			}
			for range 2 {
				var got []string
				for _, p := range res.Moved(pkgs) {
					got = append(got, p.ImportPath)
				}
				if slices.Sort(got); !slices.Equal(got, c.want) {
					t.Errorf("moved %q, want %q", got, c.want)
				}
			}
		})
	}
}

func TestAFileOfTheSameSizeAndTimeIsNotTheSameFile(t *testing.T) {
	cfg := shop(t)
	res, err := load.Load(cfg, "./...")
	if err != nil {
		t.Fatal(err)
	}
	b := filepath.Join(cfg.Dir, "b", "b.go")
	info, err := os.Stat(b)
	if err != nil {
		t.Fatal(err)
	}
	other := "package b\n\nimport _ \"example.com/n/a\"\n"
	write(t, cfg.Dir, tree{"b/b.go": other})
	if err := os.Chtimes(b, time.Now(), info.ModTime()); err != nil {
		t.Fatal(err)
	}
	if now, err := os.Stat(b); err != nil || now.Size() != info.Size() || !now.ModTime().Equal(info.ModTime()) {
		t.Fatalf("the files differ in size or time: %v %v %v", now.Size(), info.Size(), err)
	}
	if got := res.Moved(res.Packages); !slices.ContainsFunc(got, func(p *load.Package) bool { return p.ImportPath == "example.com/m/b" }) {
		t.Error("the change was not seen")
	}
}

func TestAnotherGoSumMovesTheModulesThatAreReadWithIt(t *testing.T) {
	cfg := config(t, tree{"go.mod": "module example.com/m\n\ngo 1.16\n", "a/a.go": "package a\n"}, nil)
	cfg.CacheDir = t.TempDir()
	backdate(t, cfg.Dir)
	res, err := load.Load(cfg, "./...")
	if err != nil || len(res.Roots) != 1 {
		t.Fatalf("%d packages: %v", len(res.Roots), err)
	}
	if got := res.Moved(res.Roots); len(got) != 0 {
		t.Errorf("nothing changed, %d moved", len(got))
	}
	write(t, cfg.Dir, tree{"go.sum": "example.com/x v1.0.0 h1:x\n"})
	if got := res.Moved(res.Roots); len(got) != 1 {
		t.Error("before Go 1.17 the load reads go.sum, and its change was not seen")
	}
}

func TestWhatCannotBeAskedAgainCountsAsMoved(t *testing.T) {
	p := &load.Package{ImportPath: "m/a", Dir: t.TempDir()}
	if got := (&load.Result{}).Moved([]*load.Package{p}); len(got) != 1 {
		t.Error("a result without its answers says that nothing moved")
	}
	cfg := shop(t)
	res, err := load.Load(cfg, "./...")
	if err != nil {
		t.Fatal(err)
	}
	if got := res.Moved([]*load.Package{p}); len(got) != 1 {
		t.Error("a directory the load never saw counts as unchanged")
	}
}
