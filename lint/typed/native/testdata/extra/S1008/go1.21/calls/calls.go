package calls

type counter struct{}

func (counter) Len() int { return 0 }

func one[T any](x T) int { return 0 }

func two[T, U any](x T) int { return 0 }

func instance(x int) bool {
	if one[int](x) > 0 {
		return false
	}
	return true
}

func instances(x int) bool {
	if two[int, string](x) > 0 {
		return false
	}
	return true
}

func method(c counter) bool {
	if c.Len() > 0 {
		return false
	}
	return true
}

func builtins(s []int, ch chan int, n int) (bool, bool, bool, bool) {
	a := func() bool {
		if len(s) > 0 {
			return false
		}
		return true
	}
	b := func() bool {
		if len(s) > <-ch {
			return false
		}
		return true
	}
	c := func() bool {
		if len(s) > -n {
			return false
		}
		return true
	}
	return a(), b(), c(), false
}
