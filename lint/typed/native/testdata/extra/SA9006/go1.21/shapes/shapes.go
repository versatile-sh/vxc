package shapes

type small int8

type alias = uint16

func shifts[T ~int8 | ~int64](i8 int8, u8 uint8, i16 int16, u16 uint16, i32 int32, u32 uint32, i64 int64, u64 uint64, i int, u uint, p uintptr, s small, a alias, t T) {
	_ = i8 << 8
	_ = i8 >> 7
	_ = u8 >> 8
	_ = i16 << 16
	_ = u16 >> (16)
	_ = (i32) << 32
	_ = u32 >> 31
	_ = i64 << 64
	_ = u64 >> (32 + 32)
	_ = i << 64
	_ = u >> 64
	_ = p << 64
	_ = s << 8
	_ = a << 16
	_ = t << 64
	const n = 9
	_ = i8 << n
	_ = 1 << 70 >> 70
	i8 <<= 8
	u8 >>= 8
	i16 <<= 15
	s >>= 8
	a <<= n + 7
	_ = func() int8 { return i8 << 8 }
	var arr [2]uint32
	arr[0] <<= 32
	const c int16 = 1
	_ = c >> 16
}
