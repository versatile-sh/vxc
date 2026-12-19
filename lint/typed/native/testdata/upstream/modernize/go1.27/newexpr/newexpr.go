//go:build go1.26

package newexpr

import "math"

// intVar returns a new var whose value is i.
func intVar(i int) *int { return &i }  //@ diag(re`newexpr: intVar can be an inlinable wrapper around new\(expr\)`)

func int64Var(i int64) *int64 { return &i }  //@ diag(re`newexpr: int64Var can be an inlinable wrapper around new\(expr\)`)

func stringVar(s string) *string { return &s }  //@ diag(re`newexpr: stringVar can be an inlinable wrapper around new\(expr\)`)

func varOf[T any](x T) *T { return &x }  //@ diag(re`newexpr: varOf can be an inlinable wrapper around new\(expr\)`)

//go:fix inline
func alreadyAnnotated[T any](x T) *T { return &x }  //@ diag(re`newexpr: alreadyAnnotated can be an inlinable wrapper around new\(expr\)`)

func variadic[T any](x ...T) *[]T { return &x } // nope: reject variadic functions

var (
	s struct {
		int
		string
	}
	_ = intVar(123)        //@ diag(re`newexpr: call of intVar\(x\) can be simplified to new\(x\)`)
	_ = int64Var(123)     // nope: implicit conversion from untyped int to int64
	_ = stringVar("abc")   //@ diag(re`newexpr: call of stringVar\(x\) can be simplified to new\(x\)`)
	_ = varOf(s)           //@ diag(re`newexpr: call of varOf\(x\) can be simplified to new\(x\)`)
	_ = varOf(123)         //@ diag(re`newexpr: call of varOf\(x\) can be simplified to new\(x\)`)
	_ = varOf(int64(123))  //@ diag(re`newexpr: call of varOf\(x\) can be simplified to new\(x\)`)
	_ = varOf[int](123)    //@ diag(re`newexpr: call of varOf\(x\) can be simplified to new\(x\)`)
	_ = varOf[int64](123) // nope: implicit conversion from untyped int to int64
	_ = varOf(             //@ diag(re`newexpr: call of varOf\(x\) can be simplified to new\(x\)`)
		varOf(123))  //@ diag(re`newexpr: call of varOf\(x\) can be simplified to new\(x\)`)
	_ = alreadyAnnotated[int](123)  //@ diag(re`newexpr: call of alreadyAnnotated\(x\) can be simplified to new\(x\)`)
	_ = variadic[int]()            // nope: reject variadic function calls
)

// Untyped non-constant arguments (golang/go#83039).

type flag bool

var (
	n uint
	_ = int64Var(1 << n)   // nope: implicit conversion from untyped int to int64
	_ = varOf[flag](n > 0) // nope: implicit conversion from untyped bool to flag
	_ = varOf[*int](nil)   // nope: new(nil) is ill-typed
	_ = varOf(1 << n)  //@ diag(re`newexpr: call of varOf\(x\) can be simplified to new\(x\)`)
)

// Arguments containing a func type (golang/go#83063).

var _ = varOf(func() int { return 1 }()) // nope: CheckExpr would add the func's scope to the package

func _(m uint, x int64) {
	_ = int64Var(x)  //@ diag(re`newexpr: call of int64Var\(x\) can be simplified to new\(x\)`)
	_ = int64Var(1 << m) // nope: implicit conversion from untyped int to int64

	// Constants that refer to local or imported names.
	const c = 1
	const c64 int64 = 1
	_ = intVar(c)  //@ diag(re`newexpr: call of intVar\(x\) can be simplified to new\(x\)`)
	_ = int64Var(c)          // nope: implicit conversion from untyped int to int64
	_ = int64Var(c64)  //@ diag(re`newexpr: call of int64Var\(x\) can be simplified to new\(x\)`)
	_ = intVar(math.MaxInt8)  //@ diag(re`newexpr: call of intVar\(x\) can be simplified to new\(x\)`)
}
