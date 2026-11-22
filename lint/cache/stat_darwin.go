package cache

import "syscall"

func statOf(path string) (stat, bool, error) {
	var st syscall.Stat_t
	if err := syscall.Stat(path, &st); err != nil {
		return stat{}, false, err
	}
	return stat{size: st.Size, mtime: st.Mtimespec.Nano(), ctime: st.Ctimespec.Nano(), ino: st.Ino}, true, nil
}
