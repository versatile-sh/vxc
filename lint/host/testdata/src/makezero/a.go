package makezero

func Append() []int {
	s := make([]int, 2)
	s = append(s, 1) // want "append to slice `s` with non-zero initialized length"
	return s
}

func Sized() []int {
	return make([]int, 2)
}
