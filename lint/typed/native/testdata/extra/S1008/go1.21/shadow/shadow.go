// Package shadow redeclares the predeclared booleans.
package shadow

const true = 0 == 1

func packageLevel(x bool) bool {
	if x {
		return true
	}
	return false
}

func local(x bool) bool {
	false := x
	if x {
		return false
	}
	return !false
}

func both(x bool) bool {
	const false = 1 == 1
	if x {
		return true
	}
	return false
}
