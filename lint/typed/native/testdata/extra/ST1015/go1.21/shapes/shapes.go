package shapes

func shapes(x int, v any) {
	switch x {
	case 1:
	default:
	case 2:
	}
	switch {
	default:
	case x > 1:
	}
	switch x {
	case 1:
	case 2:
	default:
	}
	switch x {
	case 1:
		fallthrough
	default:
	case 2:
	}
	switch x {
	case 1:
	default:
		fallthrough
	case 2:
	}
	switch x {
	case 1:
		x++
		fallthrough
	default:
	case 2:
	}
	switch y := x; y {
	case 1:
	default:
		x++
	case 3:
	case 4:
	}
	switch v.(type) {
	case int:
	default:
	case string:
	}
	switch x {
	case 1:
	default:
	case 2:
		switch x {
		case 3:
		default:
		case 4:
		}
	}
	switch x {
	default:
	}
	switch x {
	}
L:
	switch x {
	case 1:
		break L
	default:
	case 2:
	}
}
