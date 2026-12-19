package main

import "os"

func main() {
	_ = os.MkdirAll("/tmp/mydir", 0700|0077) //@ diag("G301: Expect directory permissions to be 0750 or less")
}
