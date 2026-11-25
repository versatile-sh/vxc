// Package shadow redeclares the predeclared float types.
package shadow

type float32 int

func float64(int) int { return 0 }

func shadowed() {
	_ = -float32(0)
	_ = float32(-0)
	_ = -float64(0)
	_ = float64(-0)
	_ = -0.0
}

func local() {
	float32 := func(int) int { return 0 }
	_ = -float32(0)
	_ = float32(-0)
}
