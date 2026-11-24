//go:build unix

package golang

import (
	"errors"
	"io/fs"
	"math"
	"os"
	"syscall"
)

func readInto(path string, buf []byte) ([]byte, error) {
	fd, err := retry(func() (int, error) {
		return syscall.Open(path, syscall.O_RDONLY|syscall.O_CLOEXEC|syscall.O_NOCTTY, 0)
	})
	if err != nil {
		return nil, &fs.PathError{Op: "open", Path: path, Err: err}
	}
	var st syscall.Stat_t
	if err := syscall.Fstat(fd, &st); err != nil || st.Mode&syscall.S_IFMT != syscall.S_IFREG && st.Mode&syscall.S_IFMT != syscall.S_IFDIR {
		_ = syscall.SetNonblock(fd, true)
		return readFile(os.NewFile(uintptr(fd), path), buf)
	}
	defer syscall.Close(fd)
	size := 0
	if st.Size < math.MaxInt32 {
		size = int(st.Size)
	}
	if cap(buf) < size+1 {
		buf = make([]byte, 0, max(size+1, 512))
	}
	data := buf[:0]
	for {
		n, err := retry(func() (int, error) { return syscall.Read(fd, data[len(data):cap(data)]) })
		if err != nil {
			return nil, &fs.PathError{Op: "read", Path: path, Err: err}
		}
		if n == 0 {
			return data, nil
		}
		data = data[:len(data)+n]
		if len(data) == cap(data) {
			data = append(data, 0)[:len(data)]
		}
	}
}

func retry(call func() (int, error)) (int, error) {
	for {
		n, err := call()
		if !errors.Is(err, syscall.EINTR) {
			return n, err
		}
	}
}
