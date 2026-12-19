package main

import "os"

const safeWritePerm = 0600

func main() {
	_ = os.WriteFile("/tmp/dat1", []byte("hello"), safeWritePerm)
	_ = os.WriteFile("/tmp/dat2", []byte("hello"), os.FileMode(safeWritePerm))
}
