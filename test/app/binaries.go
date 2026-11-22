package app

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"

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
	return os.Link(filepath.Join(b.dir(pkg), k.String()), dst) == nil
}

func (b binaries) keep(pkg string, k cache.Key, bin string) error {
	if b == "" {
		return nil
	}
	dir, name := b.dir(pkg), k.String()
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return err
	}
	if _, err := os.Stat(filepath.Join(dir, name)); err == nil {
		return nil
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
	old, _ := os.ReadDir(dir)
	for _, e := range old {
		if e.Name() != name && !strings.HasPrefix(e.Name(), ".") {
			os.Remove(filepath.Join(dir, e.Name()))
		}
	}
	return nil
}
