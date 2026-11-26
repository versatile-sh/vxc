package preallocset

func Range(in []int) []int {
	var out []int
	for _, v := range in {
		out = append(out, v)
	}
	return out
}

func Branch(n int) []int {
	var out []int // want "Consider preallocating out with capacity n"
	for i := 0; i < n; i++ {
		if i < 0 {
			continue
		}
		out = append(out, i)
	}
	return out
}
