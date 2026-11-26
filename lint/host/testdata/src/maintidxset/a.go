package maintidxset

func Simple(a int) int { // want "Function name: Simple, Cyclomatic Complexity: 2, Halstead Volume: 55.35, Maintainability Index: 70"
	if a > 0 {
		return 1
	}
	return 0
}
