package shapes

import (
	"math/rand"
	r2 "math/rand/v2"
)

type T struct{ a, b int }

type F struct {
	a int
	f float64
}

type A [2]float32

type N struct{ inner F }

func same(a, b int, s string, t T, f float64, c complex128, ff F, arr A, n N, e error, p *int, xs []int, m map[int]int, ok bool, rr *rand.Rand, rv *r2.Rand) {
	_ = a == a
	_ = a != a
	_ = (a) == (a)
	_ = a == (a)
	_ = a - a
	_ = a / a
	_ = a & a
	_ = a % a
	_ = a | a
	_ = a ^ a
	_ = a &^ a
	_ = a + a
	_ = a * a
	_ = a << a
	_ = ok && ok
	_ = ok || ok
	_ = a < a
	_ = a > a
	_ = a <= a
	_ = a >= a
	_ = s < s
	_ = t == t
	_ = t.a == t.a
	_ = t.a == t.b
	_ = f == f
	_ = c == c
	_ = ff == ff
	_ = arr == arr
	_ = n == n
	_ = e == e
	_ = p == p
	_ = xs[0] == xs[0]
	_ = m[1] == m[1]
	_ = 1 == 1
	_ = 1.0 == 1.0
	_ = 0 == 0
	_ = true == true
	_ = T{} == T{}
	_ = T{1, 2} == T{1, 2}
	_ = rand.Int() == rand.Int()
	_ = rand.Intn(5) - rand.Intn(5)
	_ = rr.Int63() == rr.Int63()
	_ = (rand.Int)() == (rand.Int)()
	_ = r2.N(5) == r2.N(5)
	_ = r2.IntN(5) == r2.IntN(5)
	_ = rv.Uint64() == rv.Uint64()
	_ = len(xs) == len(xs)
	_ = a == a /* note */
	_ = a == /* note */ a
	_ = func() int { return 1 }() == func() int { return 1 }()
	_ = struct{}{} == struct{}{}
}

var _ = T{} == T{}
var _, x = T{} == T{}, T{} == T{}
var y = T{} != T{}
var _ = T{1, 2} == T{1, 2}

func generic[I ~int, Fl ~float32 | ~int, Any any, C comparable, S interface{ ~struct{ f float64 } }](i I, fl Fl, an Any, c C, s S) {
	_ = i == i
	_ = fl == fl
	_ = an
	_ = c == c
	_ = s == s
}
