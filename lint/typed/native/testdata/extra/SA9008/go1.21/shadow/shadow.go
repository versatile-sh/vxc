package shadow

import "fmt"

func a(x any) {
	if x, ok := x.(int); ok {
		_ = x
	} else {
		fmt.Println(x)
	}
}

func b(x any) {
	if x, ok := (x).(int); ok {
		_ = x
	} else if y := x; y == 0 {
		fmt.Println(x)
	} else {
		x = 3
		fmt.Println(x)
	}
}

func c(x any) {
	if x, ok := x.(int); !ok {
		fmt.Println(x)
	}
	if x, ok := x.(string); ok {
		_ = x
	} else {
		fmt.Println(x)
	}
}

func d(x any) func() {
	if x, ok := x.(int); ok {
		_ = x
		return nil
	} else {
		return func() { fmt.Println(x) }
	}
}

func e[T any](x any) {
	if x, ok := x.(T); ok {
		_ = x
	} else {
		fmt.Println(x, &x)
	}
}

func f(x any) {
	if _, ok := x.(int); ok {
	} else {
		fmt.Println(x)
	}
	if x, ok := x.(int); ok {
		_ = x
	} else {
	}
	var p *any
	if x, ok := x.(int); ok {
		_ = x
	} else {
		p = new(any)
		_ = p
		fmt.Println(x)
	}
}

func g(x any) {
	if x, ok := x.(int); ok {
		_ = x
	} else if x, ok := any(x).(string); ok {
		_ = x
	} else {
		fmt.Println(x)
	}
}

func h(x any) {
	if x, ok := x.(int); ok {
		_ = x
	} else {
		x := 1
		fmt.Println(x)
	}
}

func _(x any) {
	if x, ok := x.(int); ok {
		_ = x
	} else {
		fmt.Println(x)
	}
}
