package gocycloset

type T struct{}

func Simple(a int) int { // want "cyclomatic complexity 2 of func `Simple` is high \\(> 1\\)"
	if a > 0 {
		return 1
	}
	return 0
}

func (T) Method(a int) int { // want "cyclomatic complexity 3 of func `\\(T\\).Method` is high \\(> 1\\)"
	if a > 0 && a < 9 {
		return 1
	}
	return 0
}

func Flat() {}

//gocyclo:ignore
func Ignored(a int) int {
	if a > 0 {
		return 1
	}
	return 0
}
