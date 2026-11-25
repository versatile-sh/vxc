// Package lib declares deprecated objects of every kind.
package lib

// Deprecated: use Fine.
func Old() {}

func Fine() {}

// Old2 does things.
//
// Deprecated: second paragraph.
func Old2() {}

// Mid is not deprecated: the notice is not at the start of a paragraph. Deprecated: no.
func Mid() {}

// Deprecated:
// a newline right after the marker.
func Newline() {}

// Deprecated: line one
// line two.
//
// And more.
func Wrapped() {}

/*
Deprecated: a block comment.
*/
func Block() {}

// Deprecated: no space after the slashes.
func NoSpace() {}

// deprecated: lower case.
func Lower() {}

// DEPRECATED: upper case.
func Upper() {}

// Deprecated: a type.
type T struct {
	// Deprecated: a field.
	F int
	// Deprecated: two names.
	A, B  int
	G     int // Deprecated: a trailing comment is not a doc comment.
	Inner struct {
		// Deprecated: nested fields are not seen.
		N int
	}
	// Deprecated: an embedded field has no name to attach to.
	E
	Kept int
}

type E struct{ X int }

// Deprecated: a method.
func (T) M() {}

func (*T) P() {}

// Deprecated: a pointer method.
func (*T) DP() {}

type I interface {
	// Deprecated: an interface method.
	Old()
	New()
	// Deprecated: an embedded interface has no name to attach to.
	J
}

type J interface{ JM() }

// Deprecated: the group.
var (
	V1 = 1
	// Deprecated: the spec overrides the group.
	V2     = 2
	V3, V4 = 3, 4
)

var (
	// Deprecated: only this one.
	W1 = 1
	W2 = 2
)

// Deprecated: constants.
const C1, C2 = 1, 2

const (
	C3 = iota
	// Deprecated: C4.
	C4
)

// Deprecated: a group of types.
type (
	G1 int
	// Deprecated: its own notice.
	G2 int
)

// Deprecated: an alias.
type Alias = E

type Slice []struct {
	// Deprecated: not seen, the struct is not the type of the declaration.
	S int
}

var Anon struct {
	// Deprecated: not seen either.
	Q int
}

type Generic[V any] struct {
	// Deprecated: a field of the parameter's type.
	Value V
	// Deprecated: a field of a fixed type.
	Count int
}

// Deprecated: a generic method.
func (Generic[V]) Get() (zero V) { return zero }

func (Generic[V]) Set(V) {}

// Deprecated: a generic function.
func GenericFunc[V any](V) {}

type unexported struct {
	// Deprecated: a field of an unexported type.
	Hidden int
}

func New() unexported { return unexported{} }

// Deprecated: this notice leaks to the next declaration.
var ()

func AfterEmptyGroup() {}

func use() {
	Old()
	var t T
	_ = t.F
}

// Deprecated: this notice leaks into the next file.
const ()
