// Package shapes holds variables and constants with doc comments of every form.
package shapes

// Good is a var.
var Good int

// Wrong is a var.
var Bad int

// Wrong is a const.
const BadConst = 1

// GoodConst is a const.
const GoodConst = 1

// Exact
var Exact int

// Wrong is two.
var Two, Three int

// Wrong is two.
var Four, five = 1, 2

// Wrong is lower.
var lower int

// Wrong is blank.
var _ = 1

// Wrong is a group.
var (
	Grouped int
)

// Wrong is a group.
const (
	// Wrong is inside.
	Inside = iota
)

var (
	// Wrong is inside.
	Inside2 int
)

/* Wrong is a block. */
var Block int

/*
Block2 is a block.
*/
var Block2 int

// Wrong is a type.
type T int

// Deprecated: use Good.
var Dep int

// The Article is a var.
var Article int

func local() {
	// Wrong is local.
	var Local int
	_ = Local
}

var Fn = func() {
	// Wrong is local.
	var Lit int
	_ = Lit
}
