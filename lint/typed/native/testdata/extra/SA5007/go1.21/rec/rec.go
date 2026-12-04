package rec

type T struct{}

func (t *T) Loop() { t.Loop() }

func (t T) Fine(n int) {
	if n > 0 {
		t.Fine(n - 1)
	}
}

func Forever() { Forever() }

func Spawn() { go Spawn() }

func Gen[X any](x X) { Gen(x) }

func Both(n int) int {
	if n == 0 {
		return 0
	}
	return Both(n - 1)
}

func Panics() {
	Panics()
	panic("x")
}

func Closure() {
	var f func()
	f = func() { f() }
	f()
}

func Deferred() { defer Deferred() }

func Multi(n int) {
	for {
		Multi(n)
	}
}
