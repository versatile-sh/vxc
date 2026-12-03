package bar

type myNoCopy1 struct{}    //@ used("myNoCopy1", true)
type myNoCopy2 struct{}    //@ used("myNoCopy2", true)
type stdlibNoCopy struct{} //@ used("stdlibNoCopy", true)
type locker struct{}       //@ used("locker", false), diag("type locker is unused")
type someStruct struct {   //@ used("someStruct", false), diag("type someStruct is unused")
	x int //@ quiet("x")
}

func (myNoCopy1) Lock()      {} //@ used("Lock", true)
func (recv myNoCopy2) Lock() {} //@ used("Lock", true), used("recv", true)
func (locker) Lock()         {} //@ used("Lock", false), diag("func locker.Lock is unused")
func (locker) Foobar()       {} //@ used("Foobar", false), diag("func locker.Foobar is unused")
func (someStruct) Lock()     {} //@ used("Lock", false), diag("func someStruct.Lock is unused")

func (stdlibNoCopy) Lock()   {} //@ used("Lock", true)
func (stdlibNoCopy) Unlock() {} //@ used("Unlock", true)

type T struct { //@ used("T", true)
	noCopy1 myNoCopy1    //@ used("noCopy1", true)
	noCopy2 myNoCopy2    //@ used("noCopy2", true)
	noCopy3 stdlibNoCopy //@ used("noCopy3", true)
	field1  someStruct   //@ used("field1", false), diag("field field1 is unused")
	field2  locker       //@ used("field2", false), diag("field field2 is unused")
	field3  int          //@ used("field3", false), diag("field field3 is unused")
}
