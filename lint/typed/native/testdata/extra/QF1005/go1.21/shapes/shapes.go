package shapes

import (
	"math"
	m "math"
)

type point struct{ x, y float64 }

const (
	two          = 2
	f32  float32 = 1.5
	f64  float64 = 1.5
	half         = 0.5
)

func pow(x, y float64, xs []float64, p point, pp *point, i int, f func() float64) {
	_ = math.Pow(x, 2)
	_ = math.Pow(x, 3)
	_ = math.Pow(x, 0)
	_ = math.Pow(x, 1)
	_ = math.Pow(x, 4)
	_ = math.Pow(x, -1)
	_ = math.Pow(x, +2)
	_ = math.Pow(x, (2))
	_ = math.Pow(x, 0x2)
	_ = math.Pow(x, 2.0)
	_ = math.Pow(x, two)
	_ = math.Pow(x, y)
	_ = math.Pow((x), 2)
	_ = math.Pow(x+y, 2)
	_ = math.Pow(x*y, 3)
	_ = math.Pow(-x, 2)
	_ = math.Pow(xs[i], 2)
	_ = math.Pow(xs[i+1], 3)
	_ = math.Pow(p.x, 2)
	_ = math.Pow(pp.y, 2)
	_ = math.Pow(f(), 2)
	_ = math.Pow(float64(i), 2)
	_ = math.Pow(2, 2)
	_ = math.Pow(2, 1)
	_ = math.Pow(2, 0)
	_ = math.Pow(2.5, 2)
	_ = math.Pow(float64(f32), 2)
	_ = math.Pow(f64, 2)
	_ = math.Pow(half, 3)
	_ = math.Pow(two, 3)
	_ = math.Pow(1<<2, 2)
	_ = math.Pow('a', 2)
	_ = (math.Pow)(x, 2)
	_ = m.Pow(x, 2)
	_ = math.Pow(x,
		2)
}

func local(x float64) float64 {
	const k = 3
	const kf = 3.0
	return math.Pow(k, 2) + math.Pow(kf, 2) + math.Pow(x, 2)
}
