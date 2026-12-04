package settings

import "fmt"

type written struct {
	keyed   int
	plain   int
	nested  inner
	Visible int
	hidden  int
}

type inner struct {
	deep int
}

type embeds struct {
	inner
	other int
}

type positional struct {
	a, b int
}

func Writes() {
	w := written{keyed: 1}
	w.plain = 2
	w.nested.deep = 3
	e := embeds{inner: inner{deep: 4}}
	e.other = 5
	p := positional{1, 2}
	_, _, _ = w, e, p
}

var counter, added int

func Posts(n int) int {
	total := 0
	for i := 0; i < n; i++ {
	}
	for j := 0; ; j++ {
		total++
		if total > n {
			break
		}
	}
	counter++
	added += 2
	return total
}

func Params(used, unused int, _ string) int {
	return used
}

func Locals() {
	a := 1
	var b, c = 2, 3
	_ = c
	d := struct{ x int }{}
	d.x = a
	fmt.Println(b)
}

type Exported struct {
	Field  int
	field  int
	Second string
}

type hiddenExported struct {
	Field int
	field int
}

func UseHidden() any { return hiddenExported{} }

func Closure() func(int) {
	return func(x int) {
		y := x
		_ = y
	}
}

type method struct{}

func (m method) exported(a int) {}

func (method) Exported(a, b int) int { return a }

func UseMethod() { method{}.exported(1) }
