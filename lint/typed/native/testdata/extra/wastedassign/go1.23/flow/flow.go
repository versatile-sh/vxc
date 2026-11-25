package flow

func diamond(a, b bool) int {
	x := 1
	if a {
		x = 2
	} else if b {
		x = 3
	} else {
		x = 4
	}
	x = 5
	if a {
		return x
	}
	return 0
}

func loopUse(n int) int {
	acc := 0
	for i := 0; i < n; i++ {
		acc = acc + i
		if acc > 10 {
			acc = 0
			continue
		}
	}
	return acc
}

func nestedLoops(n int) int {
	v := 0
	for i := 0; i < n; i++ {
		for j := 0; j < n; j++ {
			v = i * j
			for k := 0; k < n; k++ {
				v = k
				_ = v
			}
		}
	}
	return 0
}

func early(err error) error {
	res := 0
	if err != nil {
		res = 1
		return err
	}
	res = 2
	_ = res
	return nil
}
