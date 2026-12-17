package app

import (
	"context"
	"crypto/sha256"
	"debug/elf"
	"encoding/hex"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/versatile-sh/vxc/kit/cache"
	"github.com/versatile-sh/vxc/kit/load"
	"github.com/versatile-sh/vxc/test/resultcache"
)

type binaries string

func (b binaries) dir(pkg string) string {
	h := sha256.Sum256([]byte(pkg))
	return filepath.Join(string(b), hex.EncodeToString(h[:8]))
}

func (b binaries) scratch(env environment) (string, func(), error) {
	if b == "" {
		dir, err := os.MkdirTemp(env.tempDir(), "vxtest-bin-")
		return dir, func() { _ = os.RemoveAll(dir) }, err
	}
	if err := os.MkdirAll(string(b), 0o750); err != nil {
		return "", nil, err
	}
	dir, err := os.MkdirTemp(string(b), scratchPrefix)
	if err != nil {
		return "", nil, err
	}
	f, err := os.OpenFile(filepath.Join(dir, scratchLock), os.O_RDWR|os.O_CREATE, 0o600)
	if err == nil {
		_, _ = tryLock(f)
	}
	return dir, func() {
		_ = os.RemoveAll(dir)
		if f != nil {
			f.Close()
		}
	}, nil
}

const (
	scratchPrefix = ".tmp-run-"
	scratchLock   = ".lock"
	scratchYoung  = time.Minute
	scratchOld    = 7 * 24 * time.Hour
)

func (b binaries) sweep(now time.Time) {
	left, err := filepath.Glob(filepath.Join(string(b), scratchPrefix+"*"))
	if b == "" || err != nil {
		return
	}
	for _, dir := range left {
		info, err := os.Stat(dir)
		if err != nil || now.Sub(info.ModTime()) < scratchYoung {
			continue
		}
		f, err := os.OpenFile(filepath.Join(dir, scratchLock), os.O_RDWR, 0)
		if err != nil {
			if errors.Is(err, fs.ErrNotExist) && now.Sub(lastChange(dir)) > scratchOld {
				_ = os.RemoveAll(dir)
			}
			continue
		}
		if free, err := tryLock(f); free && err == nil {
			_ = os.RemoveAll(dir)
		}
		f.Close()
	}
}

func lastChange(dir string) time.Time {
	var last time.Time
	err := filepath.WalkDir(dir, func(_ string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		info, err := d.Info()
		if err == nil && info.ModTime().After(last) {
			last = info.ModTime()
		}
		return err
	})
	if err != nil {
		return time.Now()
	}
	return last
}

func (b binaries) take(pkg string, k cache.Key, dst string) bool {
	if b == "" || os.MkdirAll(filepath.Dir(dst), 0o750) != nil {
		return false
	}
	src := filepath.Join(b.dir(pkg), k.String())
	if os.Link(src, dst) != nil {
		return false
	}
	if cutShort(src) {
		_ = os.Remove(dst)
		drop(b.dir(pkg), k.String())
		return false
	}
	touch(src)
	return true
}

func cutShort(bin string) bool {
	f, err := os.Open(filepath.Clean(bin))
	if err != nil {
		return true
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil || info.Size() == 0 {
		return true
	}
	var magic [len(elf.ELFMAG)]byte
	if _, err := f.ReadAt(magic[:], 0); err != nil || string(magic[:]) != elf.ELFMAG {
		return false
	}
	e, err := elf.NewFile(f)
	if err != nil {
		return true
	}
	return slices.ContainsFunc(e.Progs, func(p *elf.Prog) bool {
		return p.Filesz > 0 && p.Off+p.Filesz > uint64(max(info.Size(), 0))
	})
}

func (b binaries) replace(ctx context.Context, dir string, o options, rf goFlags, ldflags []string, p *load.Package, k cache.Key, bin string) (string, bool) {
	dst := filepath.Join(filepath.Dir(bin), "again")
	if os.MkdirAll(dst, 0o750) != nil {
		return "", false
	}
	o.build = "go"
	if _, err := compileTests(ctx, dir, o, rf, ldflags, dst, []*load.Package{p}, nil, nil, true); err != nil {
		return "", false
	}
	made := filepath.Join(dst, execName(p.ImportPath)+".test")
	if sameBinary(bin, made) {
		return "", false
	}
	for _, dir := range append(o.patch.BinaryDirs(), string(b)) {
		drop(binaries(dir).dir(p.ImportPath), k.String())
	}
	return made, true
}

func sameBinary(a, b string) bool {
	x, err := os.Open(filepath.Clean(a))
	if err != nil {
		return false
	}
	defer x.Close()
	y, err := os.Open(filepath.Clean(b))
	if err != nil {
		return true
	}
	defer y.Close()
	same, _, err := resultcache.SameContent(x, y, 0)
	return err == nil && same
}

const inertSuffix = ".inert"

func (b binaries) inert(pkg string, k cache.Key) bool {
	if b == "" {
		return false
	}
	_, err := os.Stat(filepath.Join(b.dir(pkg), k.String()+inertSuffix))
	return err == nil
}

func (b binaries) keep(r *room, pkg string, k cache.Key, bin string, inert bool) error {
	if b == "" || !b.holds(pkg, k) && !r.reserve(sizeOf(bin)) {
		return nil
	}
	return b.store(r, pkg, k, bin, inert)
}

func (b binaries) markOnly(pkg string, k cache.Key) error {
	dir := b.dir(pkg)
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return err
	}
	return mark(dir, k.String(), true)
}

func (b binaries) holds(pkg string, k cache.Key) bool {
	return b != "" && fileExists(filepath.Join(b.dir(pkg), k.String()))
}

func sizeOf(path string) int64 {
	info, err := os.Stat(path)
	if err != nil {
		return 0
	}
	return info.Size()
}

func (b binaries) store(r *room, pkg string, k cache.Key, bin string, inert bool) error {
	dir, name := b.dir(pkg), k.String()
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return err
	}
	if _, err := os.Stat(filepath.Join(dir, name)); err == nil {
		touch(filepath.Join(dir, name))
		return mark(dir, name, inert)
	}
	r.addReserved(sizeOf(bin))
	tmp := filepath.Join(dir, ".tmp-"+name)
	_ = os.Remove(tmp)
	if err := os.Link(bin, tmp); err != nil {
		return err
	}
	if err := os.Rename(tmp, filepath.Join(dir, name)); err != nil {
		os.Remove(tmp)
		return err
	}
	touch(filepath.Join(dir, name))
	if vs := versions(dir, name); len(vs) > keptVersions {
		for _, v := range vs[keptVersions:] {
			drop(dir, v.name)
		}
	}
	return mark(dir, name, inert)
}

func mark(dir, name string, inert bool) error {
	if !inert {
		return nil
	}
	return os.WriteFile(filepath.Join(dir, name+inertSuffix), nil, 0o600)
}
