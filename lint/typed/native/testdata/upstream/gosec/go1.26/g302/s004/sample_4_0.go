package main

import "os"

const weakChmodPerm = 0777

func main() {
	_ = os.Chmod("/tmp/somefile", weakChmodPerm)
}
