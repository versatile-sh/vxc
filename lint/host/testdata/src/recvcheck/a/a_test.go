package a

type W struct{} // want `the methods of "W" use pointer receiver and non-pointer receiver\.`

func (w W) A()  {}
func (w *W) B() {}
