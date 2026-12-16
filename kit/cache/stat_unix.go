//go:build linux || darwin

package cache

import (
	"os"
	"sync"
	"syscall"
)

var (
	tracked        sync.Map
	filesystemType = fsMagic
)

func changeTracked(dev uint64, path string) bool {
	if v, ok := tracked.Load(dev); ok {
		return v.(bool)
	}
	magic, err := filesystemType(path)
	ok := err == nil && !weakChangeTime(magic)
	if err == nil {
		tracked.Store(dev, ok)
	}
	return ok
}

func statFile(f *os.File, path string) (stat, bool, error) {
	fi, err := f.Stat()
	if err != nil {
		return stat{}, false, err
	}
	st, ok := fi.Sys().(*syscall.Stat_t)
	if !ok {
		return stat{size: fi.Size(), mtime: fi.ModTime().UnixNano()}, false, nil
	}
	s, exact := fromSys(st)
	return s, exact && changeTracked(s.dev, path), nil
}

// ChangeTime is when the file of fi last changed in content or attributes, which no program can set back; zero when the
// system does not say.
func ChangeTime(fi os.FileInfo) int64 {
	st, ok := fi.Sys().(*syscall.Stat_t)
	if !ok {
		return 0
	}
	s, _ := fromSys(st)
	return s.ctime
}
