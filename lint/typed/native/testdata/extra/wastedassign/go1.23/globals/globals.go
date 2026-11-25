package globals

var handler = func() int {
	x := 1
	_ = x
	x = 2
	return 0
}

var table = map[string]func() int{
	"a": func() int {
		y := 1
		_ = y
		y = 3
		return 0
	},
}

var counter = start()

func start() int {
	z := handler()
	z = table["a"]()
	return z
}

func Use() int {
	w := counter
	_ = w
	w = 4
	return 0
}
