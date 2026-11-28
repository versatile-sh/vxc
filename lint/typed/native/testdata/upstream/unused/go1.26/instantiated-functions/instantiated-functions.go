package pkg

// https://staticcheck.dev/issues/1199

type c1 struct{} //@ used("c1", false), diag("type c1 is unused")

func Fn[T any]() {} //@ used("Fn", true), used("T", true)

func uncalled() { //@ used("uncalled", false), diag("func uncalled is unused")
	Fn[c1]()
}

type c2 struct{} //@ used("c2", true)

func Called() { //@ used("Called", true)
	Fn[c2]()
}
