package gen

func plain(n int) {
	_ = make(chan int, 0)
	_ = make([]int, n, n)
}
