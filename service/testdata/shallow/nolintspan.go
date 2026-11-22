package p

// Span lets a directive cover a statement that spans lines.
func Span(a, b int) int {
	//nolint:doc-comment
	x := g(a, // inline
		b)
	return x
}
