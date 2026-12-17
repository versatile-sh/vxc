// Package linktool builds a copy of the Go linker that can save its state, from the sources of the user's own toolchain.
// The copy writes the same binaries as the stock linker; nothing is written below GOROOT.
package linktool

import (
	"cmp"
	"context"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
)

// Toolchain is the Go installation whose linker is copied. The copy saves its state, or with Sharing it serves many links that read
// the same archives.
type Toolchain struct {
	GOROOT, Version, Tools string
	Sharing                bool
}

var errBusy = errors.New("another process builds the linker")

// ErrNotCovered is returned for a toolchain whose linker the changes were not made and checked for.
var ErrNotCovered = errors.New("this version of the Go linker is not known to vxtest")

//go:embed overlay
var overlay embed.FS

//go:embed share
var share embed.FS

type changes struct {
	files       embed.FS
	root        string
	patch       string
	added       map[string]string
	sources     []string
	known       []string
	buildFormat string
}

var saving = changes{
	files: overlay, root: "overlay", patch: "overlay/link.patch", buildFormat: "vxtest linker 1", known: knownSources,
	added: map[string]string{
		"cmd/link/internal/ld/vxstate.go":     "overlay/ld_vxstate.go.txt",
		"cmd/link/internal/loader/vxstate.go": "overlay/loader_vxstate.go.txt",
	},
	sources: linkerSources,
}

var sharing = changes{
	files: share, root: "share", patch: "share/link.patch", buildFormat: "vxtest sharing linker 1", known: knownSharing,
	added: map[string]string{
		"cmd/link/internal/ld/vxserve.go":     "share/ld_vxserve.go.txt",
		"cmd/link/internal/loader/vxshare.go": "share/loader_vxshare.go.txt",
		"runtime/vxfork.go":                   "share/runtime_vxfork.go.txt",
	},
	sources: append([]string{"runtime"}, linkerSources...),
}

func (t Toolchain) changes() changes {
	if t.Sharing {
		return sharing
	}
	return saving
}

const (
	toolName = "link"
	failed   = ".failed"
	building = ".build-"
	tried    = ".tries"

	keptLinkers = 4
	buildTries  = 3
)

var linkerSources = []string{"cmd/internal/gcprog", "cmd/internal/goobj", "cmd/internal/objabi", "cmd/link", "internal/abi", "slices", "sort"}

// Path returns where the copy for t belongs below dir. The name changes with the toolchain, its linker and the changes made here.
func Path(dir string, t Toolchain) (string, error) {
	if runtime.GOOS != "linux" || runtime.GOARCH != "amd64" {
		return "", ErrNotCovered
	}
	stock, err := os.Stat(filepath.Join(t.Tools, toolName))
	if err != nil {
		return "", err
	}
	h := sha256.New()
	c := t.changes()
	fmt.Fprintf(h, "%s\x00%s\x00%s\x00%d\x00%d\x00", c.buildFormat, t.GOROOT, t.Version, stock.Size(), stock.ModTime().UnixNano())
	if err := c.each(func(name string, content []byte) { fmt.Fprintf(h, "%s\x00%d\x00%s", name, len(content), content) }); err != nil {
		return "", err
	}
	return filepath.Join(dir, hex.EncodeToString(h.Sum(nil)[:12]), toolName), nil
}

func (c changes) each(f func(name string, content []byte)) error {
	return fs.WalkDir(c.files, c.root, func(name string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := c.files.ReadFile(name)
		if err == nil {
			f(name, b)
		}
		return err
	})
}

// Ready reports whether the copy at path was built. Wanted is true when it was not and another attempt may help: after a failure a few
// more, and none for sources that vxtest does not know.
func Ready(path string) (ready, wanted bool) {
	if fi, err := os.Stat(path); err == nil && fi.Mode().IsRegular() {
		return true, false
	}
	_, err := os.Stat(path + failed)
	return false, errors.Is(err, fs.ErrNotExist) || err == nil && tries(path) < buildTries
}

func tries(path string) int64 {
	fi, err := os.Stat(path + tried)
	if err != nil {
		return 0
	}
	return fi.Size()
}

// Retry reports whether the copy at path failed to build and will be tried again, and the first line of the reason.
func Retry(path string) (why string, again bool) {
	if _, err := os.Stat(path + failed); err != nil {
		return "", false
	}
	ready, wanted := Ready(path)
	return Failure(path), !ready && wanted
}

// Once reports true the first time it is asked about path and what, in all runs. It is false when it cannot be remembered.
func Once(path, what string) bool {
	if os.MkdirAll(filepath.Dir(path), 0o750) != nil {
		return false
	}
	f, err := os.OpenFile(path+"."+what, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return false
	}
	return f.Close() == nil
}

// Failure returns the first line of the reason why the copy at path was not built.
func Failure(path string) string {
	b, err := os.ReadFile(path + failed)
	if err != nil {
		return err.Error()
	}
	line, _, _ := strings.Cut(string(b), "\n")
	return line
}

// Forget lets Build try again after a failure.
func Forget(path string) {
	_ = os.Remove(path + failed)
	_ = os.Remove(path + tried)
}

// Build makes the copy at path, unless another process is at it. A failure is written beside it, so that a few attempts are the last ones for the
// same toolchain.
func Build(ctx context.Context, path string, t Toolchain, env []string) error {
	if ready, wanted := Ready(path); ready || !wanted {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		return err
	}
	unlock, err := lock(path + ".lock")
	if errors.Is(err, errBusy) {
		return nil
	}
	if err != nil {
		return err
	}
	defer unlock()
	if ready, wanted := Ready(path); ready || !wanted {
		return nil
	}
	sweep(path)
	if err := build(ctx, path, t, env); err != nil {
		if ctx.Err() != nil {
			return err
		}
		return errors.Join(err, count(path+tried, attempts(err)), os.WriteFile(path+failed, []byte(err.Error()+"\n"), 0o600))
	}
	Forget(path)
	return nil
}

func attempts(err error) int {
	if errors.Is(err, ErrNotCovered) {
		return buildTries
	}
	return 1
}

func count(name string, n int) error {
	f, err := os.OpenFile(name, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	_, err = f.WriteString(strings.Repeat(".", n))
	return errors.Join(err, f.Close())
}

func build(ctx context.Context, path string, t Toolchain, env []string) error {
	c := t.changes()
	sum, err := sourceSum(t.GOROOT, c.sources)
	if err != nil {
		return fmt.Errorf("%s: %w (its sources cannot be read: %w)", t.Version, ErrNotCovered, err)
	}
	if !slices.Contains(c.known, sum) {
		return fmt.Errorf("%s: %w\nsources %s", t.Version, ErrNotCovered, sum)
	}
	work, err := os.MkdirTemp(filepath.Dir(path), building)
	if err != nil {
		return err
	}
	defer os.RemoveAll(work)
	over, err := c.write(work, t.GOROOT)
	if err != nil {
		return err
	}
	tmp := filepath.Join(work, "tmp")
	if err := os.Mkdir(tmp, 0o700); err != nil {
		return err
	}
	out := filepath.Join(work, toolName)
	cmd := exec.CommandContext(ctx, filepath.Join(t.GOROOT, "bin", "go"), "build", "-p=2", "-overlay="+over, "-ldflags=-s -w", "-o", out, "cmd/link")
	cmd.Dir = work
	cmd.Env = append(buildEnv(env), "TMPDIR="+tmp, "GOROOT="+t.GOROOT, "GOTOOLCHAIN=local", "GOFLAGS=", "GOWORK=off", "GOENV=off", "GO111MODULE=on", "CGO_ENABLED=0", "GOMODCACHE="+filepath.Join(work, "mod"), "GOPROXY=off", "GOOS=linux", "GOARCH=amd64", "GOAMD64=v1", "GOEXPERIMENT=", "GOFIPS140=off", "GOMAXPROCS=2", "GOMEMLIMIT=512MiB")
	if b, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("build of the linker: %w: %s", err, strings.TrimSpace(string(b)))
	}
	return os.Rename(out, path)
}

func sweep(path string) {
	dir := filepath.Dir(path)
	left, _ := filepath.Glob(filepath.Join(dir, building+"*"))
	for _, l := range left {
		_ = os.RemoveAll(l)
	}
	type place struct {
		dir  string
		time int64
	}
	var others []place
	entries, _ := os.ReadDir(filepath.Dir(dir))
	for _, e := range entries {
		if p := filepath.Join(filepath.Dir(dir), e.Name()); p != dir && e.IsDir() {
			if fi, err := os.Stat(p); err == nil {
				others = append(others, place{p, fi.ModTime().UnixNano()})
			}
		}
	}
	slices.SortFunc(others, func(a, b place) int { return cmp.Compare(b.time, a.time) })
	for i, o := range others {
		if i >= keptLinkers-1 {
			_ = os.RemoveAll(o.dir)
		}
	}
}

func buildEnv(env []string) []string {
	var out []string
	for _, e := range env {
		switch name, _, _ := strings.Cut(e, "="); name {
		case "PATH", "HOME", "GOCACHE", "XDG_CACHE_HOME", "USER", "LANG":
			out = append(out, e)
		}
	}
	return out
}

// SourceSum returns the checksum of the sources that decide what the linker of goroot writes.
func SourceSum(goroot string) (string, error) { return sourceSum(goroot, linkerSources) }

func sourceSum(goroot string, dirs []string) (string, error) {
	src, err := os.OpenRoot(filepath.Join(goroot, "src"))
	if err != nil {
		return "", err
	}
	defer src.Close()
	fsys := src.FS()
	h := sha256.New()
	for _, dir := range dirs {
		err := fs.WalkDir(fsys, dir, func(name string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() && d.Name() == "testdata" {
				return fs.SkipDir
			}
			if d.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
				return nil
			}
			b, err := fs.ReadFile(fsys, name)
			if err != nil {
				return err
			}
			_, err = fmt.Fprintf(h, "%s/%s\x00%d\x00%s", dir, strings.TrimPrefix(name, dir+"/"), len(b), b)
			return err
		})
		if err != nil {
			return "", err
		}
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func (c changes) write(dir, goroot string) (string, error) {
	patch, err := c.files.ReadFile(c.patch)
	if err != nil {
		return "", err
	}
	src := filepath.Join(goroot, "src")
	files, err := applyPatch(string(patch), func(name string) (string, error) {
		b, err := os.ReadFile(filepath.Join(src, filepath.FromSlash(name)))
		return string(b), err
	})
	if err != nil {
		return "", err
	}
	for name, from := range c.added {
		b, err := c.files.ReadFile(from)
		if err != nil {
			return "", err
		}
		files[name] = string(b)
	}
	replace := map[string]string{}
	for name, content := range files {
		to := filepath.Join(dir, strings.ReplaceAll(name, "/", "_"))
		if err := os.WriteFile(to, []byte(content), 0o600); err != nil {
			return "", err
		}
		replace[filepath.Join(src, filepath.FromSlash(name))] = to
	}
	b, err := json.Marshal(map[string]any{"Replace": replace})
	if err != nil {
		return "", err
	}
	over := filepath.Join(dir, "overlay.json")
	return over, os.WriteFile(over, b, 0o600)
}
