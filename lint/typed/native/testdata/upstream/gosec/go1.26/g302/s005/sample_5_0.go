package main

import "os"

func main() {
	_, _ = os.OpenFile("/tmp/thing", os.O_CREATE|os.O_WRONLY, 0600|0066) //@ diag("G302: Expect file permissions to be 0600 or less")
}
