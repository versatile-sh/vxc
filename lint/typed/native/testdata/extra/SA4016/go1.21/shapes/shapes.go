package shapes

import (
	"example.com/consts"
)

const (
	First = iota
	Second
)

const Single = iota

const Zero = 0

const (
	X, Y = iota, iota
)

type Flag uint8

const (
	None Flag = iota
	Some
)

func ops(x int, u uint8, f Flag, b bool) {
	_ = x & 0
	_ = x | 0
	_ = x ^ 0
	_ = x &^ 0
	_ = x << 0
	_ = x & (0)
	_ = x & 0x0
	_ = x & -0
	_ = 0 & x
	_ = x & 1
	_ = u | 0
	_ = x & First
	_ = x | First
	_ = x ^ Single
	_ = x & Second
	_ = x & Zero
	_ = x & X
	_ = f & None
	_ = f | None
	_ = x & consts.A
	_ = x & consts.Zero
	_ = (x + 1) & 0
	_ = b && b
	const local = iota
	_ = x & local
	_ = x & (First)
}

func generic[T ~int | ~uint](x T) T {
	return x & 0
}

func mixed[T ~int | ~float64](x T) T {
	return x + 0
}

func shadow(x int) int {
	const iota = 0
	const Z = iota
	return x & Z
}
