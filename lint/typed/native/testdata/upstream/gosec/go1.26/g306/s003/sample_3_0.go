package main

import "os"

func main() {
	_ = os.WriteFile("/tmp/dat1", []byte("hello"), 0600|0044) //@ diag("G303: File creation in shared tmp directory without using ioutil.Tempfile"), diag("G306: Expect WriteFile permissions to be 0600 or less")
}
