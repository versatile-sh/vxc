package nilmap

func Declared() {
	var m map[string]int
	m["a"] = 1
}

func Made() {
	m := make(map[string]int)
	m["a"] = 1
}

func Maybe(c bool) {
	var m map[int]bool
	if c {
		m = map[int]bool{}
	}
	m[1] = true
}

func Closure() {
	var m map[int]int
	f := func() { m[1] = 2 }
	f()
}

func Captured() func() {
	var m map[int]int
	return func() { m[0] = 0 }
}

func Generic[K comparable, V any](k K, v V) {
	var m map[K]V
	m[k] = v
}

type M map[string]string

func Named() {
	var m M
	m["x"] = "y"
}

func Incr() {
	var m map[string]int
	m["n"]++
}

func Converted() {
	m := map[string]int(nil)
	m["z"] = 0
}

func Param(m map[string]int) { m["p"] = 1 }
