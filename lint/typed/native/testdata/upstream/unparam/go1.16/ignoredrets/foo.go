package foo

import "errors"

var DoWork func()

var Cond bool

func singleIgnored() rune { //@ diag("singleIgnored - result 0 (rune) is never used")
	DoWork()
	return '0'
}

func SingleIgnoredUse() {
	singleIgnored()
	_ = singleIgnored()
}

func singleNotIgnored() rune {
	DoWork()
	return '0'
}

func SingleNotIgnoredUse() {
	singleNotIgnored()
	r := singleNotIgnored()
	println(r)
}

func singleIgnoredName() (r rune) { //@ diag("singleIgnoredName - result r is never used")
	DoWork()
	return '0'
}

func SingleIgnoredNameUse() {
	singleIgnoredName()
	_ = singleIgnoredName()
}

func singleIgnoredUnderscore() (_ rune) { //@ diag("singleIgnoredUnderscore - result 0 (rune) is never used")
	DoWork()
	return '0'
}

func SingleIgnoredUnderscoreUse() {
	singleIgnoredUnderscore()
	_ = singleIgnoredUnderscore()
}

func allIgnored() (int, string) { //@ diag("allIgnored - result 0 (int) is never used") diag("allIgnored - result 1 (string) is never used")
	DoWork()
	return 2, "foo"
}

func AllIgnoredUse() {
	allIgnored()
	_, _ = allIgnored()
}

func someIgnored() (int, string) { //@ diag("someIgnored - result 1 (string) is never used")
	DoWork()
	return 2, "foo"
}

func SomeIgnoredUse() {
	someIgnored()
	i, _ := someIgnored()
	println(i)
}

func errorIgnored() (int, error) {
	DoWork()
	if Cond {
		return 3, errors.New("foo")
	}
	return 2, nil
}

func ErrorIgnoredUse() {
	errorIgnored()
	i, _ := errorIgnored()
	println(i)
}

func ignoredGoDefer() (int, string) { //@ diag("ignoredGoDefer - result 1 (string) is never used")
	DoWork()
	return 2, "bar"
}

func IgnoredGoDeferUse() {
	go ignoredGoDefer()
	defer ignoredGoDefer()
	i, _ := ignoredGoDefer()
	println(i)
}
