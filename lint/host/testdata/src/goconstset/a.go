package goconstset

const Known = "known"

func f(string) {}

func A() string {
	a := "repeated" // want "string `repeated` has 3 occurrences, make it a constant"
	b := "repeated"
	c := "repeated"
	_, _, _ = a, b, c
	f("called") // want "string `called` has 3 occurrences, make it a constant"
	f("called")
	f("called")
	x := "known" // want "string `known` has 3 occurrences, make it a constant"
	y := "known"
	z := "known"
	_, _, _ = x, y, z
	return "repeated"
}

const Dup = "known" // want "This constant is a duplicate of `Known` at testdata/src/goconstset/a.go:3:7"

func N() int {
	n := 7
	m := 7
	return n + m + 7
}
