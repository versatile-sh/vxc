package revive

func F(a int) string {
	if a > 0 {
		return "pos"
	} else {
		return "neg"
	}
}

func g(a int) {
	if a > 0 {
		println("x")
		return
	} else {
		println("y")
	}
}

func h(a int) {
	if a > 0 {
		println("a")
		println("b")
		println("c")
		println("d")
	} else {
		return
	}
}
