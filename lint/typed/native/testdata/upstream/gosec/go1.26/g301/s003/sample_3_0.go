package main

import "os"

const weakDirPerm = 0777

func main() {
	_ = os.Mkdir("/tmp/mydir", weakDirPerm)
}
