package impossible

type m interface{ m() }
type n interface{ n() }
type mn interface {
	m()
	n()
}
type mn2 interface { // same as mn
	m()
	n()
}
type e interface{ e() }

type t struct{}

func (t) m()
func (t) n()

type u struct{}

func (*u) m()

func f0() {
	var x m

	switch x.(type) { //@ diag(re`^missing cases in type switch: t, \*t, \*u$`)
	}

	switch x.(type) {
	case t:
	case *t:
	case *u:
	}

	switch x.(type) {
	case m:
	}

	switch x.(type) {
	case m:
	case *t: //@ diag(re`^ineffectual: \*t -> m$`)
	}

	switch x.(type) {
	case interface {
		m()
	}:
	case *t: //@ diag(re`^ineffectual: \*t -> interface\{m\(\)\}$`)
	}

	switch x.(type) {
	case m:
	case t: //@ diag(re`^ineffectual: t -> m$`)
	case *t: //@ diag(re`^ineffectual: \*t -> m$`)
	case *u: //@ diag(re`^ineffectual: \*u -> m$`)
	}

	// same as above but with default case:
	switch x.(type) {
	case m:
	case t: //@ diag(re`^ineffectual: t -> m$`)
	case *t: //@ diag(re`^ineffectual: \*t -> m$`)
	case *u: //@ diag(re`^ineffectual: \*u -> m$`)
	default:
	}

	// same as above but with default case not as the last case:
	switch x.(type) {
	case m:
	case t: //@ diag(re`^ineffectual: t -> m$`)
	default:
	case *t: //@ diag(re`^ineffectual: \*t -> m$`)
	case *u: //@ diag(re`^ineffectual: \*u -> m$`)
	}

	switch x.(type) {
	case t:
	case *t:
	case *u:
	case m:
	}

	switch x.(type) {
	case *u:
	case m, *t:
	}

	switch x.(type) {
	case *u:
	case *t, m:
	}

	switch x.(type) {
	case n:
	case t: //@ diag(re`^ineffectual: t -> n$`)
	case *t: //@ diag(re`^ineffectual: \*t -> n$`)
	case *u:
	}

	switch x.(type) { //@ diag(re`^missing cases in type switch: \*u$`)
	case mn:
	case *t: //@ diag(re`^ineffectual: \*t -> mn$`)
	}

	switch x.(type) {
	case m:
	case mn: //@ diag(re`^ineffectual: mn -> m$`)
	}

	switch x.(type) {
	case mn:
	case m:
	}

	switch x.(type) {
	case t:
	case n, m:
	case *t, *u: //@ diag(re`^ineffectual: \*t -> n$`), diag(re`^ineffectual: \*t -> m$`), diag(re`^ineffectual: \*u -> m$`)
	}

	switch x.(type) {
	case m, mn, n, t, *t, *u:
	}

	switch x.(type) {
	case e:
	case n:
	case *u:
	}

	switch x.(type) {
	case any:
	case *t: //@ diag(re`^ineffectual: \*t -> any$`)
	case mn: //@ diag(re`^ineffectual: mn -> any$`)
	}

	switch x.(type) {
	case *t:
	case m:
	case n:
	case any:
	}

	// Note: e.g. "*t -> mn" is true
	// but should not be reported.
	// See comment in func checkTypeSwitchIneff.
	switch x.(type) {
	case m:
	case mn: //@ diag(re`^ineffectual: mn -> m$`)
	case n:
	case mn2: //@ diag(re`^ineffectual: mn2 -> m$`), diag(re`^ineffectual: mn2 -> n$`)
	case *t: //@ diag(re`^ineffectual: \*t -> m$`), diag(re`^ineffectual: \*t -> n$`)
	}
}

func f1() {
	var x interface{}

	switch x.(type) {
	}

	switch x.(type) {
	case t:
	case *t:
	case *u:
	}

	switch x.(type) {
	case m:
	}

	switch x.(type) {
	case m:
	case *t: //@ diag(re`^ineffectual: \*t -> m$`)
	}
}

type o interface{ o() }

type t1 struct{}

func (t1) o()

type t2 struct{ f []byte } // note that type t2 is not comparable

func (t2) o()

func f2[P any, Q o, R1 comparable, R2 interface {
	comparable
	o
}, R3 t1, R4 t2, R5 t1 | float64, R6 *t1, R7 interface {
	comparable
	t1
}, R8 interface {
	comparable
	t2
}, R9 interface {
	o
	m
}, R10 interface {
	t1
	o
}]() {
	// These scenarios are not supported.
	// See the comment in func checkTypeSwitchIneff.

	var v o

	switch v.(type) {
	case P:
	case Q:
	case R1:
	case R2:
	case R3:
	case R4:
	case R5:
	case R6:
	case R7:
	case R8:
	case o:
	}

	switch v.(type) {
	case P:
	case Q:
	case R1:
	case R2:
	case R3:
	case R4:
	case R5:
	case R6:
	case R7:
	case R8:
	case t1:
	case t2:
	case *t1:
	case *t2:
	}

	switch v.(type) {
	case o:
	case P:
	case Q: //@ diag(re`^ineffectual: Q -> o$`)
	case R1:
	case R2: //@ diag(re`^ineffectual: R2 -> o$`)
	case R3:
	case R7:
	case R9: //@ diag(re`^ineffectual: R9 -> o$`)
	case R10: //@ diag(re`^ineffectual: R10 -> o$`)
	}
}
