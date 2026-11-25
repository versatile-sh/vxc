package shapes

func work() {}

func breaks(x int, v interface{}, ch chan int) {
	switch x {
	case 1:
		work()
		break
	case 2:
		break
	case 3:
		work()
		work()
		break
	default:
		work()
		break
	}
L:
	switch x {
	case 1:
		work()
		break L
	}
	switch v.(type) {
	case int:
		work()
		break
	}
	select {
	case <-ch:
		work()
		break
	}
	for {
		switch x {
		case 1:
			work()
			break
		}
		break
	}
	switch x {
	case 1:
		work()
		{
			break
		}
	case 2:
		work()
		if x > 0 {
			break
		}
	case 3:
		work()
		break
		work()
	}
}

func returns() {
	work()
	return
}

func only() {
	return
}

func empty() {}

func results() int {
	return 1
}

func named() (n int) {
	n = 1
	return
}

func nested(x int) {
	if x > 0 {
		work()
		return
	}
	{
		return
	}
}

type T struct{}

func (T) method() {
	work()
	return
}

func literals() {
	f := func() {
		work()
		return
	}
	g := func() int {
		return 1
	}
	_, _ = f, g
	defer func() {
		return
	}()
}

func middle(x int) {
	if x > 0 {
		return
	}
	work()
}
