package whitespace

func Lead() { // want "unnecessary leading newline"

	_ = 1
}

func Multi(a,
	b int) {
	if a > 0 &&
		b > 0 {
		_ = a
	}
	_ = b
}
