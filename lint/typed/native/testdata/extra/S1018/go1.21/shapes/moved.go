package shapes

//line gen.go:40
func moved(bs []int, n, off int) {
	for i := 0; i < n; i++ {
		bs[i] = bs[off+i]
	}
}
