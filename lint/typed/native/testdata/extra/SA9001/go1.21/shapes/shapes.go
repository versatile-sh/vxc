package shapes

type Chan chan int

type Alias = chan int

func done() {}

func loops(ch chan int, ro <-chan int, named Chan, alias Alias, xs []int, m map[int]int, other chan int) {
	for range ch {
		defer done()
	}
	for x := range ro {
		defer done()
		_ = x
	}
	for range named {
		defer done()
	}
	for range alias {
		defer done()
	}
	for range ch {
		defer done()
	}
	for range ch {
		defer done()
		return
	}
	for range ch {
		defer done()
		break
	}
	for range ch {
		defer done()
		if len(xs) > 0 {
			break
		}
		continue
	}
	for range ch {
		defer done()
		continue
	}
	for range ch {
		defer done()
		select {
		case <-other:
			break
		}
	}
	for range ch {
		defer func() {
			for range other {
				defer done()
			}
		}()
	}
	for range ch {
		func() {
			defer done()
			return
		}()
	}
	for range ch {
		go func() {
			defer done()
		}()
		defer done()
		defer done()
	}
	for range ch {
		for range other {
			defer done()
		}
	}
outer:
	for range ch {
		defer done()
		for range other {
			break outer
		}
	}
	for range ch {
		defer done()
		goto end
	end:
	}
	for range xs {
		defer done()
	}
	for range m {
		defer done()
	}
	for range ch {
	}
}

func generic[C ~chan int](c C) {
	for range c {
		defer done()
	}
}

func generic3[C ~chan int | ~<-chan int](c C) {
	for range c {
		defer done()
	}
}

func generic4[S ~[]int](s S) {
	for range s {
		defer done()
	}
}
