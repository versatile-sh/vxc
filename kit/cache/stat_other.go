//go:build !linux && !darwin

package cache

import "os"

func statOf(path string) (stat, bool, error) {
	fi, err := os.Stat(path)
	if err != nil {
		return stat{}, false, err
	}
	return stat{size: fi.Size(), mtime: fi.ModTime().UnixNano()}, false, nil
}

func statFile(f *os.File, _ string) (stat, bool, error) {
	fi, err := f.Stat()
	if err != nil {
		return stat{}, false, err
	}
	return stat{size: fi.Size(), mtime: fi.ModTime().UnixNano()}, false, nil
}
