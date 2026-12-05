package cache

import (
	"strings"
	"syscall"
)

func statOf(path string) (stat, bool, error) {
	var st syscall.Stat_t
	if err := syscall.Stat(path, &st); err != nil {
		return stat{}, false, err
	}
	s, exact := fromSys(&st)
	return s, exact && changeTracked(s.dev, path), nil
}

func fromSys(st *syscall.Stat_t) (stat, bool) {
	return stat{size: st.Size, mtime: st.Mtimespec.Nano(), ctime: st.Ctimespec.Nano(), ino: st.Ino, dev: uint64(uint32(st.Dev))}, true
}

func weakChangeTime(magic int64) bool { return magic != 0 }

func fsMagic(path string) (int64, error) {
	var fs syscall.Statfs_t
	if err := syscall.Statfs(path, &fs); err != nil {
		return 0, err
	}
	var name strings.Builder
	for _, c := range fs.Fstypename {
		if c == 0 {
			break
		}
		name.WriteByte(byte(c))
	}
	switch n := name.String(); {
	case strings.Contains(n, "fuse"), n == "cd9660":
		return 1, nil
	}
	return 0, nil
}
