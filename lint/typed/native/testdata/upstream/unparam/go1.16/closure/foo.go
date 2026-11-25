package foo

func ClosureUse() {
	var enclosed int
	setValue := func(v *int) { //@ diag("ClosureUse$1 - v is unused")
		enclosed = 2
	}
	var newValue int = 4
	println(enclosed)
	setValue(&newValue)
	println(enclosed)
}
