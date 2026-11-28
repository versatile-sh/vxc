package pkg

func a() { //@ used("a", false), diag("func a is unused")
	b()
}

func b() { //@ used("b", false), diag("func b is unused")
	a()
}
