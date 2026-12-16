package build

import (
	"io/fs"
	"os"
	"syscall"
)

func tryLock(name string, alone bool) (unlock func(), ok bool) {
	f, ok := lockedFile(name, alone)
	if !ok {
		return nil, false
	}
	return func() { _ = f.Close() }, true
}

func lockedFile(name string, alone bool) (*os.File, bool) {
	f, err := openFile(name, os.O_RDWR|os.O_CREATE)
	if err != nil {
		return nil, false
	}
	how := syscall.LOCK_SH
	if alone {
		how = syscall.LOCK_EX | syscall.LOCK_NB
	}
	if err := syscall.Flock(int(f.Fd()), how); err != nil {
		_ = f.Close()
		return nil, false
	}
	return f, true
}

func waitLock(name string) (unlock func(), ok bool) {
	f, err := openFile(name, os.O_RDWR|os.O_CREATE)
	if err != nil {
		return nil, false
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX); err != nil {
		_ = f.Close()
		return nil, false
	}
	return func() { _ = f.Close() }, true
}

func linkCount(fi fs.FileInfo) int64 {
	if st, ok := fi.Sys().(*syscall.Stat_t); ok {
		return int64(st.Nlink)
	}
	return 1
}
