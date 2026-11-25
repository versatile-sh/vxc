package m

func four() (int, int, int, int) { return 1, 2, 3, 4 }

type T struct{ a, b int }

func Fits() {
	a, _, _, d := four()
	_, _ = a, d
	var t T
	t.a, t.b, _, _ = four()
	(_), (_), (_), _ = four()
	if a > 0 {
		_, _, _, _ = four()
	}
	_ = func() { _, _, _, _ = four() }
	var _, _, _, _ = four()
}
