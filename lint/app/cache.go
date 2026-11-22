package app

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/versatile-sh/vxc/kit/cache"
	"github.com/versatile-sh/vxc/kit/nolint"
	"github.com/versatile-sh/vxc/kit/port"
	"github.com/versatile-sh/vxc/lint/golang"
	"github.com/versatile-sh/vxc/lint/rules"
)

const cacheSchema = "vxlint-syntax-1"

const (
	projectTier = "typed"
	depsTier    = "typed-deps"
)

func cacheRoot(flag string) (string, error) {
	if flag != "" {
		return flag, nil
	}
	dir, err := os.UserCacheDir()
	if err != nil {
		return "", fmt.Errorf("no user cache directory (set -cache-dir or -no-cache): %w", err)
	}
	return filepath.Join(dir, "vxc"), nil
}

type cacheUsage struct {
	Dir       string      `json:"dir"`
	Lint      cache.Usage `json:"lint"`
	Typed     cache.Usage `json:"typed"`
	TypedDeps cache.Usage `json:"typed_deps"`
}

func cacheCommand(args []string, out, errOut io.Writer) error {
	usage := errors.New("usage: vxlint cache clean [-results]|stats [-cache-dir dir] [-format text|json]")
	if len(args) == 0 {
		return usage
	}
	fs := flag.NewFlagSet("vxlint cache "+args[0], flag.ContinueOnError)
	fs.SetOutput(errOut)
	dirFlag := fs.String("cache-dir", "", "directory of the vxc cache (default: vxc under the user cache directory)")
	format := fs.String("format", "text", "text or json")
	results := fs.Bool("results", false, "clean: remove only the project's results, keeping the standard library and module cache packages, as a warm Go build cache keeps them")
	if err := fs.Parse(args[1:]); err != nil {
		return err
	}
	root, err := cacheRoot(*dirFlag)
	if err != nil {
		return err
	}
	switch {
	case fs.NArg() > 0 || *format != "text" && *format != "json":
		return usage
	case args[0] == "clean":
		dirs := []string{filepath.Join(root, "lint"), filepath.Join(root, projectTier)}
		if !*results {
			dirs = append(dirs, filepath.Join(root, depsTier))
		}
		var errs []error
		for _, d := range dirs {
			errs = append(errs, cache.Clean(d))
		}
		if err := errors.Join(errs...); err != nil {
			return err
		}
		fmt.Fprintf(out, "removed %s\n", strings.Join(dirs, ", "))
		return nil
	case args[0] == "stats":
		u := cacheUsage{Dir: root}
		var lerr, terr, derr error
		u.Lint, lerr = cache.Stat(filepath.Join(root, "lint"))
		u.Typed, terr = cache.Dir(filepath.Join(root, projectTier)).Usage()
		u.TypedDeps, derr = cache.Dir(filepath.Join(root, depsTier)).Usage()
		if err := errors.Join(lerr, terr, derr); err != nil {
			return err
		}
		if *format == "json" {
			enc := json.NewEncoder(out)
			enc.SetIndent("", "  ")
			return enc.Encode(u)
		}
		fmt.Fprintf(out, "dir=%s\nlint: entries=%d indexes=%d bytes=%d\ntyped: entries=%d bytes=%d\ntyped-deps: entries=%d bytes=%d\n", u.Dir, u.Lint.Entries, u.Lint.Indexes, u.Lint.Bytes, u.Typed.Entries, u.Typed.Bytes, u.TypedDeps.Entries, u.TypedDeps.Bytes)
		return nil
	}
	return usage
}

type cacheRun struct {
	dir, root, modRoot, modPath string
	build                       *golang.Build
	shallow, ignoreNolint       bool
	physical                    bool
	cfg                         *rules.Config
	chosen                      []port.SyntaxRule
}

func openCache(c cacheRun, warn io.Writer) *cache.Run {
	run, err := beginCache(c)
	if err != nil {
		fmt.Fprintf(warn, "warning: running without the result cache: %v\n", err)
	}
	return run
}

func beginCache(c cacheRun) (*cache.Run, error) {
	dir, err := cacheRoot(c.dir)
	if err != nil {
		return nil, err
	}
	store, err := cache.Open(filepath.Join(dir, "lint"), time.Now)
	if err != nil {
		return nil, err
	}
	root, err := filepath.Abs(c.root)
	if err != nil {
		return nil, err
	}
	binary, err := executableSum(store)
	if err != nil {
		return nil, err
	}
	cwd, err := os.Getwd()
	if err != nil {
		return nil, err
	}
	var dirOf string
	var settings map[string]any
	if c.cfg != nil {
		dirOf, settings = c.cfg.Dir, c.cfg.Settings
	}
	run := store.Begin(root, cache.SumOf([]byte(cacheSchema), binary[:], []byte(c.build.Key()), fmt.Append(nil, c.shallow, c.ignoreNolint, c.physical),
		[]byte(ruleNames(c.chosen)), []byte(c.modRoot), []byte(c.modPath), []byte(dirOf), fmt.Appendf(nil, "%#v", settings), []byte(cwd)))
	run.Context = fileContext(c.cfg, c.chosen)
	return run, nil
}

func executableSum(store *cache.Files) (cache.Hash, error) {
	exe, err := os.Executable()
	if err != nil {
		return cache.Hash{}, err
	}
	run := store.Begin("vxlint executable", cache.Hash{})
	sum, err := run.FileSum(exe)
	return sum, errors.Join(err, run.Close())
}

func fileContext(cfg *rules.Config, chosen []port.SyntaxRule) func(string) []byte {
	var options sync.Map
	return func(path string) []byte {
		rel := cfg.Rel(path)
		b := make([]byte, 0, len(chosen)+1)
		for _, r := range chosen {
			b = append(b, byte(cfg.Level(r.Name(), rel)))
		}
		b = append(b, byte(cfg.Level(nolint.Unused, rel)))
		key := cfg.OptionsKey(rel)
		o, ok := options.Load(key)
		if !ok {
			o, _ = options.LoadOrStore(key, fmt.Appendf(nil, "%#v", cfg.OptionsFor(rel)))
		}
		return append(b, o.([]byte)...)
	}
}
