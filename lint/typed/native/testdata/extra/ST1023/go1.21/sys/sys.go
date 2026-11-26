package sys

import "syscall"

func f() int {
	var x int = 1
	return x + len(syscall.Environ())
}
