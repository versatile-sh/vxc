package goconstignore

func f(string) {}

func A() {
	f("callme")
	f("callme")
	f("callme")
	f("other") // want "string `other` has 3 occurrences, make it a constant"
	f("other")
	f("other")
}
