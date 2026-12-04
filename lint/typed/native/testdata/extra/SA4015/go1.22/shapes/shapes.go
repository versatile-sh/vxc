package shapes

import (
	"math"
)

type num interface{ ~int | ~int64 }

type mixed interface{ ~int | ~float64 }

type flt float64

type myint int

func shapes(i int, u uint8, f float64, x flt, m myint, n int32) {
	math.Ceil(float64(i))
	math.Floor(float64(u))
	math.Trunc(float64(m))
	math.IsNaN(float64(n))
	math.IsInf(float64(i), 0)
	math.Ceil(f)
	math.Ceil(float64(x))
	math.Ceil(float64(f))
	math.Ceil(float64(float32(i)))
	math.Ceil(1)
	math.Ceil(float64(3))
	defer math.Ceil(float64(i))
	go math.Floor(float64(i))
	func() {
		math.Ceil(float64(i))
	}()
	g := math.Ceil
	g(float64(i))
}

func generic[T num, M mixed, F ~float64, A any](t T, m M, f F, a A) {
	math.Ceil(float64(t))
	math.Ceil(float64(m))
	math.Ceil(float64(f))
	math.Ceil(float64(any(a).(int)))
}
