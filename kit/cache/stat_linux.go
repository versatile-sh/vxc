package cache

import "syscall"

func statOf(path string) (stat, bool, error) {
	var st syscall.Stat_t
	if err := syscall.Stat(path, &st); err != nil {
		return stat{}, false, err
	}
	s, exact := fromSys(&st)
	return s, exact && changeTracked(s.dev, path), nil
}

func fromSys(st *syscall.Stat_t) (stat, bool) {
	return stat{size: st.Size, mtime: st.Mtim.Nano(), ctime: st.Ctim.Nano(), ino: st.Ino, dev: st.Dev}, true
}

const (
	fuseMagic     = 0x65735546
	squashfsMagic = 0x73717368
	erofsMagic    = 0xe0f5e1e2
	isofsMagic    = 0x9660
)

func weakChangeTime(magic int64) bool {
	switch magic & 0xffffffff {
	case fuseMagic, squashfsMagic, erofsMagic, isofsMagic:
		return true
	}
	return false
}

func fsMagic(path string) (int64, error) {
	var fs syscall.Statfs_t
	if err := syscall.Statfs(path, &fs); err != nil {
		return 0, err
	}
	return widen(fs.Type), nil
}

func widen[T int32 | uint32 | int64](v T) int64 { return int64(v) }
