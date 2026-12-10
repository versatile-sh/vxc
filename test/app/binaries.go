package app

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/versatile-sh/vxc/kit/cache"
)

type binaries string

func (b binaries) dir(pkg string) string {
	h := sha256.Sum256([]byte(pkg))
	return filepath.Join(string(b), hex.EncodeToString(h[:8]))
}

func (b binaries) scratch() (string, error) {
	if b == "" {
		return os.MkdirTemp("", "vxtest-bin-")
	}
	if err := os.MkdirAll(string(b), 0o750); err != nil {
		return "", err
	}
	return os.MkdirTemp(string(b), ".tmp-run-")
}

func (b binaries) take(pkg string, k cache.Key, dst string) bool {
	if b == "" || os.MkdirAll(filepath.Dir(dst), 0o750) != nil {
		return false
	}
	src := filepath.Join(b.dir(pkg), k.String())
	if os.Link(src, dst) != nil {
		return false
	}
	touch(src)
	return true
}

const inertSuffix = ".inert"

func (b binaries) inert(pkg string, k cache.Key) bool {
	if b == "" {
		return false
	}
	_, err := os.Stat(filepath.Join(b.dir(pkg), k.String()+inertSuffix))
	return err == nil
}

func (b binaries) keep(pkg string, k cache.Key, bin string, inert bool) error {
	if b == "" {
		return nil
	}
	dir, name := b.dir(pkg), k.String()
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return err
	}
	if _, err := os.Stat(filepath.Join(dir, name)); err == nil {
		touch(filepath.Join(dir, name))
		return mark(dir, name, inert)
	}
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
	path := filepath.Join(dir, name+inertSuffix)
	if !inert {
		if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
		return nil
	}
	return os.WriteFile(path, nil, 0o600)
}
