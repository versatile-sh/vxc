package gocriticparam

type pair struct{ a, b int }

func F(xs []int, ys []int) []int { // want `hugeParam: xs is heavy \(24 bytes\); consider passing it by pointer` `hugeParam: ys is heavy \(24 bytes\); consider passing it by pointer`
	xs = append(ys, 1) // want "appendAssign: append result not assigned to the same slice"
	return xs
}

func G(x int) int { // want `hugeParam: x is heavy \(8 bytes\); consider passing it by pointer`
	if x == 1 {
		return 1
	} else { // want "elseif: can replace 'else \\{if cond \\{\\}\\}' with 'else if cond \\{\\}'"
		if x == 2 {
			return 2
		}
	}
	return 0
}

func H(p pair, big [100]int) int { return p.a + big[0] } // want `hugeParam: p is heavy \(16 bytes\); consider passing it by pointer` `hugeParam: big is heavy \(800 bytes\); consider passing it by pointer`
