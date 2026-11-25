package loops

func done() {}

func ints(ch chan int) {
	for range 3 {
		defer done()
	}
	for i := range ch {
		defer func() { _ = i }()
	}
	for range func(func() bool) {} {
		defer done()
	}
}
