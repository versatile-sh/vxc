package predeclaredset

type T struct{ len int }

func (T) copy() {}

func A() {
	new := 1
	int := 2 // want "int: shadows predeclared identifier"
	_, _ = new, int
}
