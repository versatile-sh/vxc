// Note: No diagnostics should be reported for the package clause.
// See the Go spec for reference: "The package clause is not a
// declaration; the package name does not appear in any scope."
package rune

import (
	"example.com/test/analysis/miscpkgs/comparable"        //@ diag(re`^comparable: shadows predeclared identifier$`), diag(re`^comparable: same name as predeclared identifier$`)
	_ "example.com/test/analysis/miscpkgs/comparable"      // OK
	cmprbl "example.com/test/analysis/miscpkgs/comparable" // OK
	clear "example.com/test/analysis/miscpkgs/simple"      //@ diag(re`^clear: shadows predeclared identifier$`), diag(re`^clear: same name as predeclared identifier$`)
)

const complex128 = 0 //@ diag(re`^complex128: shadows predeclared identifier$`), diag(re`^complex128: same name as predeclared identifier$`)

type (
	complex struct{} //@ diag(re`^complex: shadows predeclared identifier$`), diag(re`^complex: same name as predeclared identifier$`)
)

func copy(dst, src string) {} //@ diag(re`^copy: shadows predeclared identifier$`), diag(re`^copy: same name as predeclared identifier$`)

func f1() {
	const rune = 0 //@ diag(re`^rune: same name as predeclared identifier$`), diag(re`^rune: shadows predeclared identifier$`)
	const (
		int64 = 8    //@ diag(re`^int64: shadows predeclared identifier$`), diag(re`^int64: same name as predeclared identifier$`)
		max   = 4096 //@ diag(re`^max: shadows predeclared identifier$`), diag(re`^max: same name as predeclared identifier$`)
	)
	var (
		len, cap = 16, 32                   //@ diag(re`^len: shadows predeclared identifier$`), diag(re`^cap: shadows predeclared identifier$`), diag(re`^len: same name as predeclared identifier$`), diag(re`^cap: same name as predeclared identifier$`)
		print    = func(any interface{}) {} //@ diag(re`^print: shadows predeclared identifier$`), diag(re`^any: shadows predeclared identifier$`), diag(re`^print: same name as predeclared identifier$`), diag(re`^any: same name as predeclared identifier$`)
	)

	_, _ = len, cap
	_ = print
}

func f2() {
	// No 'shadow' diagnostics should be reported for labels.
	// Labels do not conflict with identifiers that are not
	// labels and thus cannot shadow the predeclared
	// identifiers.

complex64: //@ diag(re`^complex64: same name as predeclared identifier$`)
	for {
	real: //@ diag(re`^real: same name as predeclared identifier$`)
		select {
		default:
			break real
		}
		const complex64 = real(1) //@ diag(re`^complex64: shadows predeclared identifier`), diag(re`^complex64: same name as predeclared identifier$`)
		break complex64
	}

normal:
	for {
		const normal = 42
		break normal
	}
}

// multi-level shadow.
func f3() {
	// Note: No 'shadow' diagnostics here.
	// An object with name 'nil' is declared in ancestor
	// scopes. See the file-level 'nil' declaration. Thus the
	// following declaration here does not shadow the
	// predeclared identifier.
	// Ditto for name 'comparable', which is the package name
	// of an imported package.
	nil := 0        //@ diag(re`^nil: same name as predeclared identifier$`)
	comparable := 0 //@ diag(re`^comparable: same name as predeclared identifier$`)

	if cond() {
		const iota = 9000 //@ diag(re`^iota: shadows predeclared identifier$`), diag(re`^iota: same name as predeclared identifier$`)
	}
	const iota = 9999 //@ diag(re`^iota: shadows predeclared identifier$`), diag(re`^iota: same name as predeclared identifier$`)
	if cond() {
		// Note: no 'shadow' diagnostic here.
		// The following declaration does not shadow the
		// predeclared identifier. It shadows the earlier
		// declaration in this function.
		const iota = 10000 //@ diag(re`^iota: same name as predeclared identifier$`)
	}

	if cond() {
		new := 2 //@ diag(re`^new: shadows predeclared identifier$`), diag(re`^new: same name as predeclared identifier$`)
		_ = new
	}
	new := 1 //@ diag(re`^new: shadows predeclared identifier$`), diag(re`^new: same name as predeclared identifier$`)
	if cond() {
		new := 3 //@ diag(re`^new: same name as predeclared identifier$`)
		new = 4
		_ = new
	}

	// suppress "declared and not used" compile errors.
	_ = nil
	_ = comparable
	_ = new
}

func f4[T any](n int, make func() T) {} //@ diag(re`^make: shadows predeclared identifier$`), diag(re`^make: same name as predeclared identifier$`)
func f5[error int32]() { //@ diag(re`^error: shadows predeclared identifier$`), diag(re`^error: same name as predeclared identifier$`)
	type _[error int32] interface { //@ diag(re`^error: same name as predeclared identifier$`)
		f() error
	}
	type _[make int32] struct { //@ diag(re`^make: shadows predeclared identifier$`), diag(re`^make: same name as predeclared identifier$`)
		f func() make
		g func() error
	}
}
func f6() (true bool) { return cond() } //@ diag(re`^true: shadows predeclared identifier$`), diag(re`^true: same name as predeclared identifier$`)

// variable in type switch header.
func f7() {
	someUsage := func(v any) {}

	var v any
	switch imag := v.(type) { //@ diag(re`^imag: shadows predeclared identifier$`), diag(re`^imag: same name as predeclared identifier$`)
	case int:
		someUsage(imag)
	default:
		someUsage(imag)
	}

	// Sanity check: No diagnostics should be reported.
	// The code is same as the above type switch except for
	// the variable name.
	switch vv := v.(type) {
	case int:
		someUsage(vv)
	default:
		someUsage(vv)
	}
}

// type alias.
func f8() {
	type iota = int64   //@ diag(re`^iota: shadows predeclared identifier$`), diag(re`^iota: same name as predeclared identifier$`)
	type int32 = uint16 //@ diag(re`^int32: shadows predeclared identifier$`), diag(re`^int32: same name as predeclared identifier$`)
	type byte = uint8   //@ diag(re`^byte: shadows predeclared identifier$`), diag(re`^byte: same name as predeclared identifier$`)
}

func f9() {
	var c chan int
	append := <-c //@ diag(re`^append: shadows predeclared identifier$`), diag(re`^append: same name as predeclared identifier$`)
	_ = append
}

type t1 byte

func (byte *t1) m1() {} //@ diag(re`^byte: shadows predeclared identifier$`), diag(re`^byte: same name as predeclared identifier$`)
func (t *t1) byte()  {}

type _ struct {
	int8
	int16   uint16
	normal  int32
	recover interface{ uint() uint32 }
}

type i1 interface {
	uintptr
	~float64
	normal() uint32
	new() any
}

func _() {
	f := func(_ any) {}
	f(struct{ recover interface{ uint() uint32 } }{})
	var _ interface{ new() any }
}

// anonymous function parameters, results, receiver.
func (complex) m(int8, float64) (uintptr, int32) {
	return 0, 0
}

var nil = func() {} //@ diag(re`^nil: shadows predeclared identifier$`), diag(re`^nil: same name as predeclared identifier$`)

func cond() bool { return true }

// suppress "imported and not used" compile errors
var _ = clear.X
var _ = comparable.X
var _ = cmprbl.X
