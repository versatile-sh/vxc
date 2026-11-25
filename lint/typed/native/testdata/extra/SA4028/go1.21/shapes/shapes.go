package shapes

const one = 1

func remainders(x int, u uint8, i64 int64) {
	_ = x % 1
	_ = x % (1)
	_ = x % +1
	_ = x % -1
	_ = x % 0x1
	_ = x % 01
	_ = x % 0b1
	_ = x % (+(1))
	_ = x % one
	_ = x % 2
	_ = u % 1
	_ = i64 % 1
	_ = (x % 1) + 1
	_ = 1 % 1
	_ = 1 % x
	x %= 1
	_ = x % 1 % 1
}

func generic[T ~int | ~uint](x T) T {
	return x % 1
}
