package lib

func Pairs(kv ...string) {
	if len(kv)%2 != 0 {
		panic("odd")
	}
}

func PairsEq(kv []any) {
	if len(kv)%2 == 1 {
		panic("odd")
	}
}

func Wrap(prefix string, kv ...string) {
	Pairs(kv...)
}

func Deep(kv ...string) { Wrap("", kv...) }

type Logger struct{}

func (Logger) With(kv ...any) Logger {
	if len(kv)%2 != 0 {
		panic("odd")
	}
	return Logger{}
}

func (l *Logger) Indirect(kv ...any) {
	l.With(kv...)
}

func Conditional(kv []string, check bool) {
	if check {
		if len(kv)%2 != 0 {
			panic("odd")
		}
	}
}

func Generic[T any](kv ...T) {
	if len(kv)%2 != 0 {
		panic("odd")
	}
}

func Closure() func(...int) {
	return func(kv ...int) {
		if len(kv)%2 != 0 {
			panic("odd")
		}
	}
}

func NotSlice(kv [3]int) {}
