// Package shapes holds types with doc comments of every form.
package shapes

// Good is a type.
type Good int

// A Article is a type.
type Article int

// An Another is a type.
type Another int

// The Definite is a type.
type Definite int

// the Lower is a type.
type Lower int

// A A is a type.
type A int

// A is not An.
type An int

// The The is a type.
type The int

// Wrong is a type.
type Bad int

// Alias
type Alias = int

// Wrong is an alias.
type Alias2 = int

// Wrong is generic.
type G[K any] struct{}

// Wrong is a group.
type (
	Grouped int
)

// Wrong is a group.
type (
	// Wrong is inside.
	Inside int
	Second int
)

// Wrong is a group.
type (
	Third  int
	Fourth int
)

type (
	// Wrong is inside.
	Fifth int

	// Sixth is inside.
	Sixth int

	// Wrong is inside.
	seventh int
)

// Wrong is lower.
type lower int

/* Wrong is a block. */
type Block int

/*
Block2 is a block.
*/
type Block2 int

// Wrong is a type.
//
// Deprecated: use Good.
type Deprecated int

func local() {
	// Wrong is local.
	type Local int
	_ = Local(0)
}

var _ = func() {
	// Wrong is in a literal.
	type Lit int
	_ = Lit(0)
}

// Wrong is a var.
var V int
