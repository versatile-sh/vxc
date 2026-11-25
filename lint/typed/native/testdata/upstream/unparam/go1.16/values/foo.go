package foo

import "math/rand"

var DoWork func()

const FooConst = 123

func receivesSameMany(f int) { //@ diag("receivesSameMany - f always receives 3")
	DoWork()
	if f == 0 {
		println(f)
	}
}

func receivesSameManyLit(r rune) { //@ diag("receivesSameManyLit - r always receives 'a' (97)")
	DoWork()
	if r == '0' {
		println(r)
	}
}

func receivesSameManyNamed(f int) { //@ diag("receivesSameManyNamed - f always receives FooConst (123)")
	DoWork()
	if f == 0 {
		println(f)
	}
}

func receivesSameManyMixed(f int) { //@ diag("receivesSameManyMixed - f always receives 123")
	DoWork()
	if f == 1 {
		println(f)
	}
}

func receivesSameOnce(r rune) {
	DoWork()
	if r == '1' {
		println(r)
	}
}

func receivesDifferent(r rune) {
	DoWork()
	if r == '0' {
		println(r)
	}
}

func ReceivesSameExported(r rune) {
	DoWork()
	if r == '0' {
		println(r)
	}
}

func receivesCallExpr(r rune) {
	DoWork()
	if r == '0' {
		println(r)
	}
}

func randRune() rune { return rune(rand.Int31()) }

func withVariadic(s ...string) {
	DoWork()
	println(len(s))
}

func receivesSameFromGenerated(f int) { //@ diag("receivesSameFromGenerated - f always receives int(2) (2)")
	DoWork()
	if f == 4 {
		println(f)
	}
}

func receivesSameNil(v interface{}) { //@ diag("receivesSameNil - v always receives nil")
	DoWork()
	if v != nil {
		println(v)
	}
}

func receivesSameInterface(v interface{}) { //@ diag("receivesSameInterface - v always receives 123")
	DoWork()
	if v == false {
		println(v)
	}
}

func receivesInterfaceDiffType(v interface{}) {
	DoWork()
	if v == false {
		println(v)
	}
}

func CallReceivers() {
	receivesSameMany(3)
	receivesSameMany(3)
	receivesSameMany(3)
	receivesSameMany(3)
	receivesSameManyLit('a')
	receivesSameManyLit('a')
	receivesSameManyLit('a')
	receivesSameManyLit('a')
	receivesSameManyNamed(FooConst)
	receivesSameManyNamed(FooConst)
	receivesSameManyNamed(FooConst)
	receivesSameManyNamed(FooConst)
	receivesSameManyMixed(FooConst)
	receivesSameManyMixed(FooConst)
	receivesSameManyMixed(123)
	receivesSameManyMixed(int(123))
	receivesSameOnce('b')
	receivesDifferent('a')
	receivesDifferent('b')
	receivesDifferent('c')
	receivesDifferent('d')
	ReceivesSameExported('b')
	ReceivesSameExported('b')
	ReceivesSameExported('b')
	ReceivesSameExported('b')
	receivesCallExpr(randRune())
	receivesCallExpr(randRune())
	receivesCallExpr(randRune())
	receivesCallExpr(randRune())
	receivesSameNil(nil)
	receivesSameNil(nil)
	receivesSameNil(nil)
	receivesSameNil(nil)
	receivesSameInterface(123)
	receivesSameInterface(123)
	receivesSameInterface(123)
	receivesSameInterface(123)
	receivesInterfaceDiffType((*int)(nil))
	receivesInterfaceDiffType((*int)(nil))
	receivesInterfaceDiffType((*int)(nil))
	receivesInterfaceDiffType((*uint)(nil))
	withVariadic()
}
