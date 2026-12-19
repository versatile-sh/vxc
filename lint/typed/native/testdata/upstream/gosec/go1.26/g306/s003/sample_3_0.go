package main

import "os"

func main() {
	_ = os.WriteFile("/tmp/dat1", []byte("hello"), 0600|0044)
}
