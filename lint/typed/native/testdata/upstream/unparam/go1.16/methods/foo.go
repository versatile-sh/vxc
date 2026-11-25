package foo

// FooType is exported, as otherwise go/ssa gets rid of it.
type FooType int

func (f FooType) allUsed(a FooType) FooType { return f + a }

func (f FooType) oneUnused(a FooType) FooType { return 2 * f } //@ diag("(FooType).oneUnused - a is unused")
