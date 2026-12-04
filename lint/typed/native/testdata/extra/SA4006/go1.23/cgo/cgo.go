package cgo

/*
static int twice(int x) { return 2 * x; }
*/
import "C"

func Twice(n int) int {
	r := C.twice(C.int(n))
	r = C.twice(C.int(n + 1))
	v := int(r)
	v = 3
	return v
}

func Finalized(c bool) []int {
	var out []int
	out = append(out, 1)
	if c {
		return nil
	}
	return out
}
