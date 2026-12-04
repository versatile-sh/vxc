package goconst

func Repeat() {
	_ = "repeated-value" //@ diag(`has 3 occurrences, make it a constant`)
	_ = "repeated-value"
	_ = "repeated-value"
	_ = 4242
	_ = 4242
	_ = 4242
}
