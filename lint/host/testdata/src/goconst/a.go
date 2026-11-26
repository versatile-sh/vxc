package goconst

const Known = "known"

func f(string) {}

func A() string {
	a := "repeated" // want "string `repeated` has 4 occurrences, make it a constant"
	b := "repeated"
	c := "repeated"
	_, _, _ = a, b, c
	f("called")
	f("called")
	f("called")
	x := "known" // want "string `known` has 3 occurrences, but such constant `Known` already exists"
	y := "known"
	z := "known"
	_, _, _ = x, y, z
	return "repeated"
}

const Dup = "known"
