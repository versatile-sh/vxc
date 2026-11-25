package main

func OneUnused(a, b uint) uint { //@ diag("OneUnused - b is unused")
	a += 1
	return a
}

type FnType func(a, b int) int

func ImplementsButUnused(a, b int) int { //@ diag("ImplementsButUnused - b is unused")
	a *= 4
	return a
}

func main() {
	var f FnType
	f(2, 3)
}
