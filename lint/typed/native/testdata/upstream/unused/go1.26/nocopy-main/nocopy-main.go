package main

type myNoCopy1 struct{}   //@ used("myNoCopy1", true)
type myNoCopy2 struct{}   //@ used("myNoCopy2", true)
type wrongLocker struct{} //@ used("wrongLocker", false), diag("type wrongLocker is unused")
type someStruct struct {  //@ used("someStruct", false), diag("type someStruct is unused")
	x int //@ quiet("x")
}

func (myNoCopy1) Lock()      {} //@ used("Lock", true)
func (recv myNoCopy2) Lock() {} //@ used("Lock", true), used("recv", true)
func (wrongLocker) lock()    {} //@ used("lock", false), diag("func wrongLocker.lock is unused")
func (wrongLocker) unlock()  {} //@ used("unlock", false), diag("func wrongLocker.unlock is unused")
func (someStruct) Lock()     {} //@ used("Lock", false), diag("func someStruct.Lock is unused")

type T struct { //@ used("T", true)
	noCopy1 myNoCopy1   //@ used("noCopy1", true)
	noCopy2 myNoCopy2   //@ used("noCopy2", true)
	field1  someStruct  //@ used("field1", false), diag("field field1 is unused")
	field2  wrongLocker //@ used("field2", false), diag("field field2 is unused")
	field3  int         //@ used("field3", false), diag("field field3 is unused")
}

func main() { //@ used("main", true)
	_ = T{}
}
