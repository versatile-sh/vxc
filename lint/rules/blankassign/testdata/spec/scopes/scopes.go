package m

func four() (int, int, int, int) { return 1, 2, 3, 4 }

type T struct{ x int }

type G[K any] struct{ k K }

func Plain() {
	_, _, _, _ = four()
}

func (T) Value() {
	_, _, _, _ = four()
}

func (t *T) Pointer() {
	t.x, _, _, _ = four()
}

func (G[K]) Generic() {
	_, _, _, _ = four()
}

func Gen[K any](k K) {
	_, _, _, _ = four()
}

func init() {
	_, _, _, _ = four()
}

func Labeled() {
L:
	_, _, _, _ = four()
	goto L
}

func Block() {
	{
		_, _, _, _ = four()
	}
}

func Nested(c chan int, v any) {
	if true {
		_, _, _, _ = four()
	}
	if _, _, _, _ = four(); true {
	}
	for i := 0; i < 1; i++ {
		_, _, _, _ = four()
	}
	for range 1 {
		_, _, _, _ = four()
	}
	switch {
	case true:
		_, _, _, _ = four()
	default:
		_, _, _, _ = four()
	}
	switch v.(type) {
	case int:
		_, _, _, _ = four()
	}
	select {
	case <-c:
		_, _, _, _ = four()
	default:
		_, _, _, _ = four()
	}
}

func Literals() {
	func() {
		_, _, _, _ = four()
	}()
	go func() {
		_, _, _, _ = four()
	}()
	defer func() {
		_, _, _, _ = four()
	}()
	f := func() {
		_, _, _, _ = four()
	}
	f()
}

func Declared() {
	var _, _, _, _ = four()
	var a, _, _, _ = four()
	_ = a
	const _, _, _, _ = 1, 2, 3, 4
}

func Ranges() {
	for range []int{} {
	}
	for range []int{} {
	}
}

func NoBody()

var Package = func() int {
	_, _, _, _ = four()
	return 0
}()

var _, _, _, _ = four()

var Inline = func() int { _, _, _, _ = four(); return 0 }
