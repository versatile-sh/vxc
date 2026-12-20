package main

import "os"

const safeWritePerm = 0600

func main() {
	_ = os.WriteFile("/tmp/dat1", []byte("hello"), safeWritePerm)              //@ diag("G303: File creation in shared tmp directory without using ioutil.Tempfile")
	_ = os.WriteFile("/tmp/dat2", []byte("hello"), os.FileMode(safeWritePerm)) //@ diag("G303: File creation in shared tmp directory without using ioutil.Tempfile")
}
