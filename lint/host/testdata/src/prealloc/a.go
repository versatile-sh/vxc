package prealloc

func Range(in []int) []int {
	var out []int // want "Consider preallocating out with capacity len\\(in\\)"
	for _, v := range in {
		out = append(out, v)
	}
	return out
}

func Branch(in []int) []int {
	var out []int
	for _, v := range in {
		if v < 0 {
			continue
		}
		out = append(out, v)
	}
	return out
}

func For(n int) []int {
	var out []int
	for i := 0; i < n; i++ {
		out = append(out, i)
	}
	return out
}
