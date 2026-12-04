package load_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/versatile-sh/vxc/kit/load"
)

const modMainV11 = "module example.com/m\n\ngo 1.22\n\nrequire example.com/dep v1.1.0\n"

var plain = tree{
	"go.mod":        modMain,
	"a.go":          "package m\n\nimport _ \"example.com/dep\"\n",
	"sub/s.go":      "package sub\n\nimport _ \"errors\"\n",
	"sub/s_test.go": "package sub\n",
}

var twoVersions = tree{
	"cache/download/example.com/dep/@v/v1.0.0.mod": "module example.com/dep\n\ngo 1.22\n",
	"cache/download/example.com/dep/@v/v1.1.0.mod": "module example.com/dep\n\ngo 1.22\n",
	"example.com/dep@v1.0.0/go.mod":                "module example.com/dep\n\ngo 1.22\n",
	"example.com/dep@v1.0.0/dep.go":                "package dep\n",
	"example.com/dep@v1.1.0/go.mod":                "module example.com/dep\n\ngo 1.22\n",
	"example.com/dep@v1.1.0/dep.go":                "package dep\n\nimport _ \"strings\"\n",
	"example.com/dep@v1.1.0/more.go":               "package dep\n",
}

// TestIndexSeesEveryEditOfTheMainModule loads once to fill the index, edits the module, and requires the next indexed load
// to equal a load without an index.
func TestIndexSeesEveryEditOfTheMainModule(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(t *testing.T, cfg *load.Config)
	}{
		{"file edited, size changed", func(t *testing.T, cfg *load.Config) {
			t.Helper()
			write(t, cfg.Dir, tree{"sub/s.go": "package sub\n\nimport _ \"errors\"\nimport _ \"strings\"\n"})
		}},
		{"file edited, same size, new mtime", func(t *testing.T, cfg *load.Config) {
			t.Helper()
			write(t, cfg.Dir, tree{"sub/s.go": "package sub\n\nimport _ \"unsafe\"\n"})
		}},
		{"file added", func(t *testing.T, cfg *load.Config) {
			t.Helper()
			write(t, cfg.Dir, tree{"sub/extra.go": "package sub\n\nimport _ \"io\"\n"})
		}},
		{"file removed", func(t *testing.T, cfg *load.Config) {
			t.Helper()
			if err := os.Remove(filepath.Join(cfg.Dir, "sub/s_test.go")); err != nil {
				t.Fatal(err)
			}
		}},
		{"directory added", func(t *testing.T, cfg *load.Config) {
			t.Helper()
			write(t, cfg.Dir, tree{"newpkg/n.go": "package newpkg\n\nimport _ \"os\"\n"})
		}},
		{"directory removed", func(t *testing.T, cfg *load.Config) {
			t.Helper()
			if err := os.RemoveAll(filepath.Join(cfg.Dir, "sub")); err != nil {
				t.Fatal(err)
			}
		}},
		{"go.mod requires another version", func(t *testing.T, cfg *load.Config) {
			t.Helper()
			write(t, cfg.Dir, tree{"go.mod": modMainV11})
		}},
		{"go.mod replaces the module with a directory", func(t *testing.T, cfg *load.Config) {
			t.Helper()
			write(t, cfg.Dir, tree{
				"go.mod":            modMain + "\nreplace example.com/dep => ./local\n",
				"local/go.mod":      "module example.com/dep\n\ngo 1.22\n",
				"local/replaced.go": "package dep\n\nimport _ \"os\"\n",
			})
		}},
		{"nested go.mod cuts a package out", func(t *testing.T, cfg *load.Config) {
			t.Helper()
			write(t, cfg.Dir, tree{"sub/go.mod": "module example.com/m/sub\n\ngo 1.22\n"})
		}},
		{"build tags changed", func(t *testing.T, cfg *load.Config) {
			t.Helper()
			write(t, cfg.Dir, tree{"sub/tagged.go": "//go:build special\n\npackage sub\n\nimport _ \"bytes\"\n"})
			cfg.Tags = []string{"special"}
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			cfg := config(t, plain, twoVersions)
			cfg.CacheDir = t.TempDir()
			backdate(t, cfg.Dir)
			_ = summary(t, cfg)
			_ = summary(t, cfg)
			c.mutate(t, &cfg)
			backdate(t, cfg.Dir)
			warm := summary(t, cfg)
			cfg.CacheDir = ""
			if cold := summary(t, cfg); warm != cold {
				t.Errorf("indexed load:\n%s\nload without an index:\n%s", warm, cold)
			}
		})
	}
}

// TestIndexHoldsOneEntryPerDirectory pins the size of the index: a directory edited again and again replaces its entry.
func TestIndexHoldsOneEntryPerDirectory(t *testing.T) {
	cfg := config(t, plain, twoVersions)
	cfg.CacheDir = t.TempDir()
	backdate(t, cfg.Dir)
	_ = summary(t, cfg)
	want := load.IndexEntries(cfg.CacheDir)
	if want == 0 {
		t.Fatal("nothing indexed")
	}
	for _, body := range []string{"package sub\n\nimport \"errors\"\n\nvar _ = errors.New\n", "package sub\n", "package sub\n\nimport _ \"io\"\n"} {
		write(t, cfg.Dir, tree{"sub/s.go": body})
		backdate(t, cfg.Dir)
		_ = summary(t, cfg)
	}
	if got := load.IndexEntries(cfg.CacheDir); got != want {
		t.Errorf("index holds %d entries after three edits of one file, want %d", got, want)
	}
}

// TestIndexSurvivesADamagedFile requires a truncated or foreign index file to load as an empty one and be repaired.
func TestIndexSurvivesADamagedFile(t *testing.T) {
	cfg := config(t, plain, twoVersions)
	cfg.CacheDir = t.TempDir()
	backdate(t, cfg.Dir)
	want := summary(t, cfg)
	files := load.IndexFiles(cfg.CacheDir)
	if len(files) == 0 {
		t.Fatal("no index shard written")
	}
	originals := make(map[string][]byte, len(files))
	for _, p := range files {
		raw, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		originals[p] = raw
	}
	for name, damage := range map[string]func([]byte) []byte{
		"truncated": func(raw []byte) []byte { return raw[:len(raw)/2] },
		"garbage":   func([]byte) []byte { return []byte("not an index") },
		"flipped byte": func(raw []byte) []byte {
			return append(append([]byte{}, raw[:len(raw)-40]...), append([]byte{raw[len(raw)-40] ^ 1}, raw[len(raw)-39:]...)...)
		},
	} {
		for _, p := range files {
			if err := os.WriteFile(p, damage(originals[p]), 0o600); err != nil {
				t.Fatal(err)
			}
		}
		if got := summary(t, cfg); got != want {
			t.Errorf("%s index changed the result:\n%s\nwant:\n%s", name, got, want)
		}
		if n := load.IndexEntries(cfg.CacheDir); n == 0 {
			t.Errorf("%s index was not repaired", name)
		}
	}
}

// TestIndexDoesNotReadOrRewriteUnrelatedModuleShards guards against a monolithic cross-repository index: loading one
// module must write to its own shard and leave another module's shard unread and untouched.
func TestIndexDoesNotReadOrRewriteUnrelatedModuleShards(t *testing.T) {
	a := config(t, tree{"go.mod": "module example.com/a\n\ngo 1.22\n", "a.go": "package a\n"}, nil)
	b := config(t, tree{"go.mod": "module example.com/b\n\ngo 1.22\n", "b.go": "package b\n"}, nil)
	a.Tests, b.Tests = false, false
	a.CacheDir = t.TempDir()
	b.CacheDir = a.CacheDir
	backdate(t, a.Dir)
	backdate(t, b.Dir)
	_ = summary(t, a)
	shardsA := load.IndexFiles(a.CacheDir)
	if len(shardsA) == 0 {
		t.Fatal("module a wrote no shard")
	}
	origA := make(map[string][]byte, len(shardsA))
	for _, p := range shardsA {
		raw, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		origA[p] = raw
		if err := os.Chmod(p, 0); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.Chmod(p, 0o600) })
	}
	_ = summary(t, b)
	shardsB := load.IndexFiles(a.CacheDir)
	if len(shardsB) <= len(shardsA) {
		t.Fatalf("module b shared module a's shard: %d shards total, %d after a", len(shardsB), len(shardsA))
	}
	for _, p := range shardsA {
		if err := os.Chmod(p, 0o600); err != nil {
			t.Fatal(err)
		}
		got, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		if string(got) != string(origA[p]) {
			t.Errorf("loading module b rewrote module a's shard %s", p)
		}
	}
}

// TestIndexKeepsTheEntriesOfOtherLoads requires a load of one module to leave the entries another one wrote in the same cache.
func TestIndexKeepsTheEntriesOfOtherLoads(t *testing.T) {
	a := config(t, plain, twoVersions)
	b := config(t, tree{"go.mod": "module example.com/other\n\ngo 1.22\n", "o.go": "package other\n"}, nil)
	a.CacheDir, b.CacheDir = t.TempDir(), ""
	b.CacheDir = a.CacheDir
	backdate(t, a.Dir)
	backdate(t, b.Dir)
	_ = summary(t, a)
	first := load.IndexEntries(a.CacheDir)
	_ = summary(t, b)
	if got := load.IndexEntries(a.CacheDir); got <= first {
		t.Errorf("index holds %d entries after a second module, %d after the first: the second load dropped the first's", got, first)
	}
}

// TestIndexServesGOROOTAndTheModuleCacheWithoutReadingThem is the speed guard: GOROOT and module cache directories are
// listed and read once, ever; a warm load must not touch them, so it still succeeds with those directories unreadable.
func TestIndexServesGOROOTAndTheModuleCacheWithoutReadingThem(t *testing.T) {
	if os.Geteuid() == 0 && testing.Short() {
		t.Skip("root reads unreadable directories")
	}
	cfg := config(t, tree{"go.mod": modMain, "a.go": "package m\n\nimport (\n\t_ \"example.com/dep\"\n\t_ \"fakestd\"\n)\n"}, twoVersions)
	cfg.GOROOT, cfg.GoVersion, cfg.CacheDir = filepath.Join(t.TempDir(), "goroot"), "go1.27.3", t.TempDir()
	write(t, cfg.GOROOT, tree{"src/fakestd/s.go": "package fakestd\n\nimport _ \"example.com/dep\"\n"})
	backdate(t, cfg.Dir)
	want := summary(t, cfg)
	for _, d := range []string{filepath.Join(cfg.GOROOT, "src/fakestd"), filepath.Join(cfg.GOMODCACHE, "example.com/dep@v1.0.0")} {
		if err := os.Chmod(d, 0); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.Chmod(d, 0o750) })
	}
	if got := summary(t, cfg); got != want {
		t.Errorf("warm load with GOROOT and module cache directories unreadable:\n%s\nwant:\n%s", got, want)
	}
}
