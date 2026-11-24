//go:build !unix

package golang

import "os"

func readInto(path string, buf []byte) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	return readFile(f, buf)
}
