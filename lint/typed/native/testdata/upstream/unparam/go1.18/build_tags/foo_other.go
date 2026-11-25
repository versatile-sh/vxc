//go:build other
// +build other

package foo

func multipleImpls(f int) int32 {
	DoWork()
	return int32(f)
}

func (f FooType) multImplsMethod(f2 int) uint32 {
	DoWork()
	return uint32(f)
}

func (f *FooType) multImplsMethod2(f3 int) int64 {
	DoWork()
	return int64(*f)
}
