package shapes

type S struct {
	ok  bool
	ptr *bool
	m   map[string]bool
}

func (s S) get() bool { return s.ok }

type B bool

func ident(x bool) bool {
	if x {
		return true
	}
	return false
}

func identNot(x bool) bool {
	if x {
		return false
	}
	return true
}

func parens(x bool, a, b int) bool {
	if x {
		return (true)
	}
	return (false)
}

func parensCompare(a, b int) bool {
	if a == b {
		return false
	}
	return true
}

func not(x bool) bool {
	if !x {
		return false
	}
	return true
}

func notParen(a, b bool) bool {
	if !(a && b) {
		return false
	}
	return true
}

func and(a, b bool) bool {
	if a && b {
		return true
	}
	return false
}

func or(a, b bool) bool {
	if a || b {
		return false
	}
	return true
}

func selector(s S) bool {
	if s.ok {
		return false
	}
	return true
}

func method(s S) bool {
	if s.get() {
		return false
	}
	return true
}

func index(s S) bool {
	if s.m["x"] {
		return false
	}
	return true
}

func star(s S) bool {
	if *s.ptr {
		return false
	}
	return true
}

func receive(ch chan bool) bool {
	if <-ch {
		return false
	}
	return true
}

func assertion(v interface{}) bool {
	if v.(bool) {
		return false
	}
	return true
}

func literal(v interface{}) bool {
	if func() bool { return v == nil }() {
		return false
	}
	return true
}

func eq(a, b int) bool {
	if a == b {
		return false
	}
	return true
}

func neq(a, b int) bool {
	if a != b {
		return false
	}
	return true
}

func lss(a, b int) bool {
	if a < b {
		return false
	}
	return true
}

func gtr(a, b int) bool {
	if a > b {
		return false
	}
	return true
}

func leq(a, b int) bool {
	if a <= b {
		return false
	}
	return true
}

func geq(a, b int) bool {
	if a >= b {
		return false
	}
	return true
}

func lenZero(xs []int) bool {
	if len(xs) > 0 {
		return false
	}
	return true
}

func capZero(xs []int) bool {
	if cap(xs) > (0) {
		return false
	}
	return true
}

func copyZero(xs, ys []int) bool {
	if copy(xs, ys) > +0 {
		return false
	}
	return true
}

func lenMinusZero(xs []int) bool {
	if len(xs) > -0 {
		return false
	}
	return true
}

func lenOne(xs []int) bool {
	if len(xs) > 1 {
		return false
	}
	return true
}

func lenConst(xs []int) bool {
	const none = 0
	if len(xs) > none {
		return false
	}
	return true
}

func lenSum(xs []int) bool {
	if len(xs) > 0+0 {
		return false
	}
	return true
}

func lenParens(xs []int) bool {
	if (len)(xs) > 0 {
		return false
	}
	return true
}

func lenWrapped(xs []int) bool {
	if (len(xs)) > 0 {
		return false
	}
	return true
}

func lenRight(xs []int) bool {
	if 0 < len(xs) {
		return false
	}
	return true
}

func lenShadowed(xs []int) bool {
	len := func([]int) int { return 0 }
	if len(xs) > 0 {
		return false
	}
	return true
}

func otherCall(s S) bool {
	if size(s) > 0 {
		return false
	}
	return true
}

func size(S) int { return 0 }

func lenTrue(xs []int) bool {
	if len(xs) > 0 {
		return true
	}
	return false
}

func typed(x bool) B {
	if x {
		return true
	}
	return false
}

func same(x bool) bool {
	if x {
		return true
	}
	return true
}

func two(x bool) (bool, error) {
	if x {
		return true, nil
	}
	return false, nil
}

func value(x, y bool) bool {
	if x {
		return y
	}
	return false
}

func withInit(f func() bool) bool {
	if y := f(); y {
		return true
	}
	return false
}

func withElse(x bool) bool {
	if x {
		return true
	} else {
		return false
	}
}

func emptyElse(x bool) bool {
	if x {
		return true
	} else {
	}
	return false
}

func emptyStatementElse(x bool) bool {
	if x {
		return true
	} else {

	}
	return false
}

func elseIf(x, y bool) bool {
	if x {
		return true
	} else if y {
	}
	return false
}

func series(x, y bool) bool {
	if x {
		return false
	}
	if y {
		return true
	}
	return false
}

func seriesOfThree(x, y, z bool) bool {
	if x {
		return false
	}
	z = !z
	if y {
		return true
	}
	return false
}

func labeledSeries(x, y bool) bool {
	goto L
L:
	if x {
		return false
	}
	if y {
		return true
	}
	return false
}

func labeled(x bool) bool {
	goto L
L:
	if x {
		return true
	}
	return false
}

func labeledReturn(x bool) bool {
	if !x {
		goto R
	}
	if x {
		return true
	}
R:
	return false
}

func nestedBlock(x bool) bool {
	{
		if x {
			return true
		}
	}
	return false
}

func nestedReturn(x bool) bool {
	if x {
		{
			return true
		}
	}
	{
		{
			return false
		}
	}
}

func nestedTwo(x bool) bool {
	{
		x = !x
		if x {
			return true
		}
	}
	return false
}

func longer(x bool) bool {
	if x {
		x = !x
		return true
	}
	return false
}

func inLiteral() func(bool) bool {
	return func(x bool) bool {
		if x {
			return true
		}
		return false
	}
}

func inLoop(xs []bool) bool {
	for _, x := range xs {
		if x {
			return true
		}
		return false
	}
	return false
}

func inCase(n int, x bool) bool {
	switch n {
	case 1:
		if x {
			return true
		}
		return false
	case 2:
		{
			if x {
				return true
			}
			return false
		}
	}
	return false
}

func inSelect(ch chan int, x bool) bool {
	select {
	case <-ch:
		if x {
			return true
		}
		return false
	}
}

func (s S) receiver() bool {
	if s.ok {
		return true
	}
	return false
}

func multiline(a, b,
	c int) bool {
	if a == b ||
		b == c {
		return true
	}
	return false
}

func multilineCompare(a, b int) bool {
	if a+
		b > b*
		a {
		return false
	}
	return true
}

type pair struct{ a, b int }

func keptParens(p pair) bool {
	if (pair{1, 2} == p) {
		return false
	}
	return true
}

func keptParensIdent(p pair, x bool) bool {
	if (x || pair{1, 2} == p) {
		return true
	}
	return false
}

func keptParensNot(p pair) bool {
	if !(pair{1, 2} == p) {
		return false
	}
	return true
}
