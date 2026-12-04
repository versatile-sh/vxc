package pkg

type t1 struct{} //@ used("t1", false), diag("type t1 is unused")

func (t1) Fn() {} //@ used("Fn", false), diag("func t1.Fn is unused")

type t2 struct{} //@ used("t2", true)

func (*t2) Fn() {} //@ used("Fn", true)

func init() { //@ used("init", true)
	(*t2).Fn(nil)
}

type t3 struct{} //@ used("t3", false), diag("type t3 is unused")

func (t3) fn() //@ used("fn", false), diag("func t3.fn is unused")
