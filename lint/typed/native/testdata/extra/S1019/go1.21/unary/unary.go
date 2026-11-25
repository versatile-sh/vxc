package unary

func sizes(ch chan int, n int) {
	_ = make([]int, <-ch)
	_ = make([]int, -n)
	_ = make([]int, +n)
	_ = make(chan int, <-ch)
	_ = make(chan int, -n)
	_ = make(chan int, +0)
	_ = make(chan int, -0)
	_ = make(chan int, -(0))
}
