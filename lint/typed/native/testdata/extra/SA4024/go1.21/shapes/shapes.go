package shapes

func lengths(s []int, m map[int]int, ch chan int, str string, a [3]int) {
	_ = len(s) < 0
	_ = cap(s) < 0
	_ = 0 > len(s)
	_ = 0 > cap(ch)
	_ = len(m) < 0
	_ = len(str) < 0
	_ = len(a) < 0
	_ = (len(s)) < (0)
	_ = (len)(s) < 0
	_ = len(s) < 0x0
	_ = len(s) < -0
	_ = len(s) <= 0
	_ = len(s) < 1
	_ = 0 < len(s)
	_ = len(s) > 0
	_ = 0 >= len(s)
	_ = len(s)+1 < 0
	_ = len(s) < 0 || cap(s) < 0
}

func shadowed(s []int) bool {
	len := func([]int) int { return -1 }
	return len(s) < 0
}

func generic[S ~[]int](s S) bool {
	return len(s) < 0
}
