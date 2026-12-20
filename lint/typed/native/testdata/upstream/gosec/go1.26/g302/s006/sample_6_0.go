package main

import "os"

const safeFilePerm = 0600

func main() {
	_ = os.Chmod("/tmp/somefile", safeFilePerm)
	_, _ = os.OpenFile("/tmp/thing", os.O_CREATE|os.O_WRONLY, os.FileMode(safeFilePerm))
}
