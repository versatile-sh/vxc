package pkg

type iface interface { //@ used("iface", false), diag("type iface is unused")
	foo() //@ quiet("foo")
}

type t1 struct{} //@ used("t1", false), diag("type t1 is unused")
func (t1) foo()  {} //@ used("foo", false), diag("func t1.foo is unused")

type t2 struct{} //@ used("t2", true)

func (t t2) bar(arg int) (ret int) { //@ quiet("t"), used("bar", false), quiet("arg"), quiet("ret"), diag("func t2.bar is unused")
	return 0
}

func init() { //@ used("init", true)
	_ = t2{}
}

type t3 struct { //@ used("t3", false), diag("type t3 is unused")
	a int //@ quiet("a")
	b int //@ quiet("b")
}

type T struct{} //@ used("T", true)

func fn1() { //@ used("fn1", false), diag("func fn1 is unused")
	meh := func(arg T) { //@ quiet("meh"), quiet("arg")
	}
	meh(T{})
}

type localityList []int //@ used("localityList", false), diag("type localityList is unused")

func (l *localityList) Fn1() {} //@ quiet("l"), used("Fn1", false), diag("func (*localityList).Fn1 is unused")
func (l *localityList) Fn2() {} //@ quiet("l"), used("Fn2", false), diag("func (*localityList).Fn2 is unused")
