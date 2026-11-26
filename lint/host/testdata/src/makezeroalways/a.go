package makezeroalways

func Sized() []int {
	s := make([]int, 2) // want "slice `s` does not have non-zero initial length"
	return s
}

func Zero() []int {
	return make([]int, 0, 2)
}
