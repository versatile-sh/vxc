package shapes

import (
	"math"
	m "math"

	"example.com/fakemath"
)

type U uint16

type T struct{ u uint8 }

const zero = 0

func compares(u uint, u8 uint8, u16 U, u32 uint32, u64 uint64, i int, i8 int8, i16 int16, i32 int32, i64 int64, p uintptr, t T, f float64) {
	_ = u < 0
	_ = 0 > u
	_ = u >= 0
	_ = 0 <= u
	_ = u > 0
	_ = u <= 0
	_ = u == 0
	_ = u < (0)
	_ = u < -0
	_ = u < 0x0
	_ = u < zero
	_ = p < 0
	_ = u8 > math.MaxUint8
	_ = u8 > 255
	_ = u8 >= 255
	_ = 255 >= u8
	_ = 255 < u8
	_ = math.MaxUint8 < u8
	_ = math.MaxUint8 <= u8
	_ = u8 <= math.MaxUint8
	_ = u8 > (255)
	_ = u8 > (math.MaxUint8)
	_ = u8 > m.MaxUint8
	_ = u8 > fakemath.MaxUint8
	_ = u8 > 254
	_ = t.u > 255
	_ = u16 > math.MaxUint16
	_ = u16 >= 65535
	_ = u32 > math.MaxUint32
	_ = u64 > math.MaxUint64
	_ = u > math.MaxUint64
	_ = u >= math.MaxUint64
	_ = i8 < math.MinInt8
	_ = i8 < -128
	_ = i8 <= -128
	_ = i8 >= -128
	_ = -128 <= i8
	_ = i8 > math.MaxInt8
	_ = i8 >= 127
	_ = i8 < fakemath.MinInt8
	_ = i8 < -(128)
	_ = i16 < math.MinInt16
	_ = i16 > math.MaxInt16
	_ = i32 < math.MinInt32
	_ = i32 >= math.MaxInt32
	_ = i64 < math.MinInt64
	_ = i64 > math.MaxInt64
	_ = i < math.MinInt64
	_ = i > math.MaxInt64
	_ = i < 0
	_ = f < 0
	_ = f > math.MaxFloat64
	_ = u8 > 255 && i < 0
	_ = 0 > 0
}

func generic[T ~uint8 | ~uint16](x T) bool {
	return x < 0 || x >= 0 || x > 255
}

func core[T ~uint8](x T) bool {
	return x > 255 || x > math.MaxUint8 || 0 > x
}

func signed[T ~int8](x T) bool {
	return x < math.MinInt8 || x > 127
}

func mixed[T ~int8 | ~uint8](x T) bool {
	return x < 0 || x > 127
}
