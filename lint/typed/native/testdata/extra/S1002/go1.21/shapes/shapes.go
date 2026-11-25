package shapes

type B bool

type A = bool

const (
	typed   bool = true
	untyped      = false
	custom  B    = true
	alias   A    = true
)

func compares(x bool, b B, i int, p *bool, m map[string]bool, f func() bool) {
	_ = x == true
	_ = x == false
	_ = x != true
	_ = x != false
	_ = true == x
	_ = false != x
	_ = (x) == true
	_ = x == (true)
	_ = x == typed
	_ = x == untyped
	_ = b == custom
	_ = b == true
	_ = x == alias
	_ = !x == false
	_ = !x == true
	_ = !!x == false
	_ = *p == true
	_ = m["k"] == false
	_ = f() == true
	_ = (i > 0) == true
	_ = i > 0 == false
	_ = true == true
	_ = x ==
		true
	if x == true {
		return
	}
}

func shadowed(x bool) bool {
	const true = false
	return x == true
}

func shadowedVar(x bool) bool {
	true := x
	return x == true
}

func generic[T ~bool, U ~bool | ~int, V any](t T, u U, v V) {
	_ = t == true
	_ = any(v) == true
	_ = any(u) == true
}
