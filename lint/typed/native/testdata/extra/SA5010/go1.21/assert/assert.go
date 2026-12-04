package assert

type A interface{ M() int }

type B interface{ M() string }

type C interface {
	M() int
	N(int)
}

type D interface {
	M() string
	N(string)
}

type E interface{ M() int }

func Impossible(a A) {
	_ = a.(B)
	_, _ = a.(D)
	_ = a.(C)
	_ = a.(E)
}

func Switch(a A) {
	switch a.(type) {
	case B:
	case D:
	case E:
	}
}

func Concrete(a any) {
	_ = a.(int)
}

type G[T any] interface{ M() T }

func Generic(a A) {
	_ = a.(G[string])
	_ = a.(G[int])
}

func GenericFunc[T A](x T) {
	_ = any(x).(B)
}

func Closure(a A) func() {
	return func() { _ = a.(B) }
}

type unexported interface{ m() int }

type other interface{ m() bool }

func Unexported(u unexported) { _ = u.(other) }

type Embeds interface {
	B
	O()
}

func Embedded(a A) { _ = a.(Embeds) }
