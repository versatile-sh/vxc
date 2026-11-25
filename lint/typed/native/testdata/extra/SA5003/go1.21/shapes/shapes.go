package shapes

import "os"

func f() {}

func shapes(x bool, ch chan int) {
	for {
		defer f()
	}
}

func withReturn(x bool) {
	for {
		defer f()
		if x {
			return
		}
	}
}

func withBreak(x bool) {
	for {
		defer f()
		if x {
			break
		}
	}
}

func nestedBreak(ch chan int) {
	for {
		defer f()
		for {
			break
		}
	}
}

func selectBreak(ch chan int) {
	for {
		defer f()
		select {
		case <-ch:
			break
		}
	}
}

func labelled() {
outer:
	for {
		defer f()
		for {
			continue outer
		}
	}
}

func literal() {
	for {
		defer f()
		func() {
			defer f()
			return
		}()
	}
}

func nested() {
	for {
		for {
			defer f()
		}
	}
}

func counted() {
	for i := 0; ; i++ {
		defer f()
	}
}

func conditioned(x bool) {
	for x {
		defer f()
	}
}

func ranged(ch chan int) {
	for range ch {
		defer f()
	}
}

func exits() {
	for {
		defer f()
		os.Exit(1)
	}
}

func jumps() {
	for {
		defer f()
		goto out
	}
out:
}

func panics() {
	for {
		defer f()
		panic(1)
	}
}

func deferredLiteral() {
	for {
		defer func() {
			return
		}()
	}
}
