package shapes

func loops(xs []int, ch chan int, v any) {
	for _, x := range xs {
		switch x {
		case 1:
			break
		case 2:
			_ = x
			break
		case 3:
			if x > 0 {
				break
			}
		case 4:
			if x > 0 {
				_ = x
			} else {
				break
			}
		case 5:
			if x > 0 {
				break
			} else if x < 0 {
				break
			}
		case 6:
			if x > 0 {
			} else {
				break
			}
		case 7:
			{
				break
			}
		default:
			break
		}
	}
	for i := 0; i < 3; i++ {
		select {
		case <-ch:
			break
		default:
			break
		}
	}
	for {
		switch v.(type) {
		case int:
			break
		}
		break
	}
outer:
	for {
		switch {
		case true:
			break outer
		}
	}
	for {
		if true {
			switch {
			case true:
				break
			}
		}
		break
	}
	for range xs {
	inner:
		switch {
		case true:
			break inner
		}
	labelled:
		switch {
		case true:
			break
		}
		goto labelled
	}
	for range xs {
		switch {
		case true:
			for {
				break
			}
		case false:
		}
	}
	switch {
	case true:
		break
	}
}
