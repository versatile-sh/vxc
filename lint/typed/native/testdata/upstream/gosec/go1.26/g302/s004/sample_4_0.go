package main

import "os"

const weakChmodPerm = 0777

func main() {
	_ = os.Chmod("/tmp/somefile", weakChmodPerm) //@ diag("G302: Expect file permissions to be 0600 or less")
}
