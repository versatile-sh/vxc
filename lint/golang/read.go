package golang

import (
	"io"
	"math"
	"os"
)

func readFile(f *os.File, buf []byte) ([]byte, error) {
	defer f.Close()
	size := 0
	if info, err := f.Stat(); err == nil && info.Size() < math.MaxInt32 {
		size = int(info.Size())
	}
	if cap(buf) < size+1 {
		buf = make([]byte, 0, max(size+1, 512))
	}
	data := buf[:0]
	for {
		n, err := f.Read(data[len(data):cap(data)])
		data = data[:len(data)+n]
		if err == io.EOF {
			return data, nil
		}
		if err != nil {
			return nil, err
		}
		if len(data) == cap(data) {
			data = append(data, 0)[:len(data)]
		}
	}
}
