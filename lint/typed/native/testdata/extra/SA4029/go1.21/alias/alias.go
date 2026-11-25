package alias

import "example.com/shapes"

func sorts(xs []int) {
	xs = shapes.Ints(xs)
	_ = xs
}
