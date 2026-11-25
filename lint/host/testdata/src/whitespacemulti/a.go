package whitespacemulti

func Multi(a,
	b int) { // want "multi-line statement should be followed by a newline"
	if a > 0 &&
		b > 0 { // want "multi-line statement should be followed by a newline"
		_ = a
	}
	_ = b
}
