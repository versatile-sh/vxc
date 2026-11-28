package tests

func onlyInTests() int { return 1 }

func nowhere() {}

var sink int

type fixture struct {
	name string
	size int
}
