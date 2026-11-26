// Package shapes holds functions and methods with doc comments of every form.
package shapes

// Good does something.
func Good() {}

// Bad does something.
func Worse() {}

// Exact
func Exact() {}

// Exactly is not Exact.
func Exactly2() {}

// Deprecated: use Good.
func Old() {}

// Deprecated:use Good.
func Old2() {}

/*
Block does something.
*/
func Block() {}

/* Whatever */
func Block2() {}

/**/
func Empty() {}

// unexported doc
func unexported() {}

// T is a type.
type T struct{}

// Method does something.
func (T) Method() {}

// Wrong does something.
func (T) Right() {}

// Wrong does something.
func (*T) Pointer() {}

// Wrong does something.
func (t *T) Named() {}

type lower struct{}

// Wrong does something.
func (lower) Exported() {}

// Wrong does something.
func (*lower) Exported2() {}

// G is generic.
type G[K comparable] struct{}

// Wrong does something.
func (G[K]) Gen() {}

// Wrong does something.
func (*G[K]) GenPointer() {}

// G2 is generic.
type G2[K comparable, V any] struct{}

// Wrong does something.
func (G2[K, V]) Gen2() {}

// Wrong does something.
func (*G2[K, V]) Gen2Pointer() {}

type g[K any] struct{}

// Wrong does something.
func (g[K]) Hidden() {}

//go:noinline
func Directive() {}

//go:noinline

// Directive2 does something.
func Directive2() {}

var _ = func() {}

// Func does something.
var Func = func() {}
