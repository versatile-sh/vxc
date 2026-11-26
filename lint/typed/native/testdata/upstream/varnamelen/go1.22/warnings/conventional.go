package warnings

import (
	"context"
	"testing"
)

// TODO: add *testing.F once we switch to Go 1.18

func Variable_Conventional() {
	var (
		c2 context.Context //@ diag(`variable name 'c2' is too short for the scope of its usage`)
		b2 *testing.B      //@ diag(`variable name 'b2' is too short for the scope of its usage`)
		m2 *testing.M      //@ diag(`variable name 'm2' is too short for the scope of its usage`)
		p2 *testing.PB     //@ diag(`variable name 'p2' is too short for the scope of its usage`)
		t2 *testing.T      //@ diag(`variable name 't2' is too short for the scope of its usage`)
		t3 testing.TB      //@ diag(`variable name 't3' is too short for the scope of its usage`)
	)
	// fill
	// fill
	// fill
	// fill
	// fill
	_ = c2
	_ = b2
	_ = m2
	_ = p2
	_ = t2
	_ = t3
}

func Param_Conventional(c2 context.Context, //@ diag(`parameter name 'c2' is too short for the scope of its usage`)
	b2 *testing.B, //@ diag(`parameter name 'b2' is too short for the scope of its usage`)
	m2 *testing.M, //@ diag(`parameter name 'm2' is too short for the scope of its usage`)
	p2 *testing.PB, //@ diag(`parameter name 'p2' is too short for the scope of its usage`)
	t2 *testing.T, //@ diag(`parameter name 't2' is too short for the scope of its usage`)
	t3 testing.TB) { //@ diag(`parameter name 't3' is too short for the scope of its usage`)
	// fill
	// fill
	// fill
	// fill
	// fill
	_ = c2
	_ = b2
	_ = m2
	_ = p2
	_ = t2
	_ = t3
}
