package regular

import "io"

var (
	ErrA = newSomeTypeWithPtr()
	ErrB = newSomeTypeWithPtr2()
	ErrC = newSomeTypeWithoutPtr()
	ErrD = newSomeTypeWithoutPtr2()
	ErrE = new(SomeTypeWithPtr)
	ErrF = &SomeTypeWithPtr{}
	ErrG = SomeTypeWithoutPtr{}

	AErr = newSomeTypeWithPtr() //@ diag("the sentinel error name `AErr` should conform to the `ErrXxx` format")
	BErr = newSomeTypeWithPtr2() //@ diag("the sentinel error name `BErr` should conform to the `ErrXxx` format")
	CErr = newSomeTypeWithoutPtr() //@ diag("the sentinel error name `CErr` should conform to the `ErrXxx` format")
	DErr = newSomeTypeWithoutPtr2() //@ diag("the sentinel error name `DErr` should conform to the `ErrXxx` format")
	EErr = new(SomeTypeWithPtr) //@ diag("the sentinel error name `EErr` should conform to the `ErrXxx` format")
	FErr = &SomeTypeWithPtr{} //@ diag("the sentinel error name `FErr` should conform to the `ErrXxx` format")
	GErr = SomeTypeWithoutPtr{} //@ diag("the sentinel error name `GErr` should conform to the `ErrXxx` format")

	AErrr error = newSomeTypeWithPtr2() //@ diag("the sentinel error name `AErrr` should conform to the `ErrXxx` format")
	BErrr error = newSomeTypeWithoutPtr() //@ diag("the sentinel error name `BErrr` should conform to the `ErrXxx` format")
	CErrr error = new(SomeTypeWithPtr) //@ diag("the sentinel error name `CErrr` should conform to the `ErrXxx` format")
	DErrr error = &SomeTypeWithPtr{} //@ diag("the sentinel error name `DErrr` should conform to the `ErrXxx` format")
	EErrr error = SomeTypeWithoutPtr{} //@ diag("the sentinel error name `EErrr` should conform to the `ErrXxx` format")

	ErrByAnonymousFunc = func() error { return nil }
	ByAnonymousFuncErr = func() error { return io.EOF }() //@ diag("the sentinel error name `ByAnonymousFuncErr` should conform to the `ErrXxx` format")
)

var (
	InitializedLaterError            error //@ diag("the sentinel error name `InitializedLaterError` should conform to the `ErrXxx` format")
	InitializedLaterImplicitError    SomeTypeWithoutPtr //@ diag("the sentinel error name `InitializedLaterImplicitError` should conform to the `ErrXxx` format")
	InitializedLaterImplicitPtrError *SomeTypeWithPtr //@ diag("the sentinel error name `InitializedLaterImplicitPtrError` should conform to the `ErrXxx` format")
)

func init() {
	InitializedLaterError = newSomeTypeWithPtr()
	InitializedLaterImplicitError = newSomeTypeWithoutPtr()
	InitializedLaterImplicitPtrError = newSomeTypeWithPtr2()
}

func newSomeTypeWithPtr() error {
	return new(SomeTypeWithPtr)
}

func newSomeTypeWithPtr2() *SomeTypeWithPtr {
	return nil
}

func newSomeTypeWithoutPtr() SomeTypeWithoutPtr {
	return SomeTypeWithoutPtr{}
}

func newSomeTypeWithoutPtr2() error {
	return SomeTypeWithoutPtr{}
}
