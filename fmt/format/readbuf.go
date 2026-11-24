package format

import (
	"io"
	"os"
)

const keptReadBytes = 1 << 20

// ReadFile reads path into the checker's own buffer, which the next ReadFile on the same checker overwrites; a nil
// checker, or a file past 1 MiB, gets a buffer of its own.
func (c *Checker) ReadFile(path string, size int64) ([]byte, error) {
	if c == nil || size >= keptReadBytes {
		return os.ReadFile(path)
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	buf := c.read[:0]
	if want := int(size) + 512; cap(buf) < want {
		buf = make([]byte, 0, want)
	}
	for {
		n, err := f.Read(buf[len(buf):cap(buf)])
		buf = buf[:len(buf)+n]
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		if len(buf) == cap(buf) {
			buf = append(buf, 0)[:len(buf)]
		}
	}
	if cap(buf) <= keptReadBytes {
		c.read = buf
	}
	return buf, nil
}
