package main

import "os"

const weakDirPerm = 0777

func main() {
	_ = os.Mkdir("/tmp/mydir", weakDirPerm) //@ diag("G301: Expect directory permissions to be 0750 or less")
}
