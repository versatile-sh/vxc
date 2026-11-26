package unsafe

import "unsafe"

func f() uintptr {
	var x int = 1
	return unsafe.Sizeof(x)
}
