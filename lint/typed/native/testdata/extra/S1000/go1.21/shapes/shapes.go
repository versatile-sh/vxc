package shapes

func selects(ch chan int, out chan int, xs []int) {
	for {
		select {
		case <-ch:
		}
	}
	for {
		select {
		case x := <-ch:
			_ = x
		}
	}
	for {
		select {
		case x, ok := <-ch:
			_, _ = x, ok
		}
	}
	var x int
	for {
		select {
		case x = <-ch:
		}
	}
	for {
		select {
		case (<-ch):
		}
	}
	for {
		select {
		case x = (<-ch):
		}
	}
	for {
		select {
		case out <- 1:
		}
	}
	for {
		select {
		default:
		}
	}
	for {
	L:
		select {
		case <-ch:
			break L
		}
	}
	for {
		{
			select {
			case <-ch:
			}
		}
	}
	for {
		{
			{
				select {
				case <-ch:
				}
			}
		}
	}
	for {
		{
		M:
			select {
			case <-ch:
				break M
			}
		}
	}
	for {
		select {
		case <-ch:
		}
		_ = x
	}
	for len(xs) > 0 {
		select {
		case <-ch:
		}
	}
	for i := 0; ; i++ {
		select {
		case <-ch:
		}
	}
	for range xs {
		select {
		case <-ch:
		}
	}
	select {
	case <-ch:
	}
	select {
	case <-ch:
	case <-out:
	}
	select {
	case <-ch:
	default:
	}
	select {}
	for {
		select {
		case <-ch:
		case <-out:
		}
	}
	for {
		select {
		case <-ch:
			for {
				select {
				case <-out:
				}
			}
		}
	}
	for {
		select {
		case v := <-func() chan int { return ch }():
			_ = v
		}
	}
	for {
		select {
		case <-ch:
		}
	}
}
