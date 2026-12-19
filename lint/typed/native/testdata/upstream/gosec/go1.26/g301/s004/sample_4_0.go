package main

import "os"

func main() {
	_ = os.MkdirAll("/tmp/mydir", 0700|0077)
}
