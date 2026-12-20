package main

import "os"

const safeDirPerm = 0750

func main() {
	_ = os.Mkdir("/tmp/mydir", safeDirPerm)
}
