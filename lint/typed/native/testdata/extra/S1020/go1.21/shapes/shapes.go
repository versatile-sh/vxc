package shapes

type T struct{ x any }

func asserts(x any, t T, p *T) {
	if _, ok := x.(int); ok && x != nil {
	}
	if _, ok := x.(int); x != nil && ok {
	}
	if _, ok := (x).(int); (ok) && (x != nil) {
	}
	if _, ok := x.(int); ok && (x) != (nil) {
	}
	if _, ok := x.(int); ok && x != nil && true {
	}
	if _, ok := x.(int); ok || x != nil {
	}
	if _, ok := x.(int); ok && nil != x {
	}
	if _, ok := t.x.(int); ok && t.x != nil {
	}
	if _, ok := x.(int); ok && t.x != nil {
	}
	if y, ok := x.(int); ok && x != nil {
		_ = y
	}
	var ok bool
	if _, ok = x.(int); ok && x != nil {
	}
	if _, ok := x.(int); ok && x != nil {
	} else {
	}
	if x != nil {
		if _, ok := x.(int); ok {
		}
	}
	if (x) != nil {
		if _, ok := (x).(int); ok {
		}
	}
	if x != nil {
	inner:
		if _, ok := x.(int); ok {
			goto inner
		}
	}
	if x != nil {
		{
			if _, ok := x.(int); ok {
			}
		}
	}
	if x != nil {
		if _, ok := x.(int); ok {
		} else {
		}
	}
	if x != nil {
		if _, ok := x.(int); ok {
		} else {
			_ = ok
		}
	}
	if x != nil {
		if _, ok := x.(int); ok {
		}
	} else {
	}
	if x != nil {
		if _, ok := x.(int); ok {
		}
		_ = 1
	}
	if t.x != nil {
		if _, ok := t.x.(int); ok {
		}
	}
	if x != nil {
		if _, ok := t.x.(int); ok {
		}
	}
	if x := x; x != nil {
		if _, ok := x.(int); ok {
		}
	}
	_ = p
	f := func(v any) {
		if _, ok := v.(error); ok && v != nil {
		}
	}
	_ = f
}

func shadow(x any) {
	nil := any(nil)
	if _, ok := x.(int); ok && x != nil {
	}
}

func generic[T any](x any) {
	if _, ok := x.(T); ok && x != nil {
	}
}
