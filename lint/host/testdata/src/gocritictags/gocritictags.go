package gocritictags

type pair struct{ a, b int }

func F(xs []int, ys []int) []int {
	xs = append(ys, 1)
	return xs
}

func G(x int) int {
	if x == 1 {
		return 1
	} else { // want "elseif: can replace 'else \\{if cond \\{\\}\\}' with 'else if cond \\{\\}'"
		if x == 2 {
			return 2
		}
	}
	return 0
}

func H(p pair, big [100]int) int { return p.a + big[0] } // want `hugeParam: big is heavy \(800 bytes\); consider passing it by pointer`
