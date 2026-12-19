package main

import "os"

const weakWritePerm = 0777

func main() {
	_ = os.WriteFile("/tmp/dat1", []byte("hello"), weakWritePerm)
}
