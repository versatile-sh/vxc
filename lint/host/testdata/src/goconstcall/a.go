package goconstcall

func f(string) {}

func A() {
	f("callme") // want "string `callme` has 3 occurrences, make it a constant"
	f("callme")
	f("callme")
}
