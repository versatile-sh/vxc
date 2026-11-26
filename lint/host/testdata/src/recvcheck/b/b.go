package b

type X struct{} // want `the methods of "X" use pointer receiver and non-pointer receiver\.`

func (x X) A()  {}
func (x *X) B() {}
