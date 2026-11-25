package shapes

func shapes(ch chan int, x bool) {
	for {
		select {
		case <-ch:
		default:
		}
	}
	for {
		select {
		default:
		case <-ch:
		}
	}
	for {
		select {
		case <-ch:
		default:
			// only a comment
		}
	}
	for {
		select {
		case <-ch:
		default:
			_ = x
		}
	}
	for {
		{
			select {
			default:
			}
		}
	}
	for {
	inner:
		select {
		case <-ch:
			break inner
		default:
		}
	}
	for x {
		select {
		default:
		}
	}
	for i := 0; ; {
		_ = i
		select {
		default:
		}
	}
	for {
		select {
		default:
		}
		_ = x
	}
	for {
		select {}
	}
	for {
		for {
			select {
			default:
			}
		}
	}
	for range ch {
		select {
		default:
		}
	}
}
