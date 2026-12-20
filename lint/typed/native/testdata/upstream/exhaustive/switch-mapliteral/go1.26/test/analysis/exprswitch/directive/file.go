package directive

type t1 int

const (
	x0 t1 = iota
	x1
)

func f1() {
	//exhaustive:badname
	switch { //@ diag(re`^error parsing comment directives: invalid name "badname"$`)
	}

	//exhaustive:enforce
	//exhaustive:ignore
	switch { //@ diag(re`^error parsing comment directives: conflicting directives$`)
	}

	//exhaustive:enforce
	switch { //@ diag(re`^enforce directive present and expression switch not checked: no switch expression$`)
	}

	//exhaustive:enforce
	switch int(0) { //@ diag(re`^enforce directive present and expression switch not checked: switch expression type is not an enumerated type$`)
	}

	switch t1(0) { //@ diag(re`^missing cases in expression switch: x1$`)
	case x0:
	}

	//exhaustive:ignore
	switch t1(0) {
	case x0:
	}

	//exhaustive:enforce
	switch t1(0) { //@ diag(re`^missing cases in expression switch: x1$`)
	case x0:
	}

	//exhaustive:ignore
	switch t1(0) {
	case x0:
		switch t1(0) { //@ diag(re`^missing cases in expression switch: x0$`)
		case x1:
		}
	}

	switch t1(0) { //@ diag(re`^missing cases in expression switch: x1$`)
	case x0:
		//exhaustive:ignore
		switch t1(0) {
		case x1:
		}
	}
}

func g1() {
	//exhaustive:badname
	_ = map[any]any{} //@ diag(re`^error parsing comment directives: invalid name "badname"$`)

	//exhaustive:enforce
	//exhaustive:ignore
	_ = map[any]any{} //@ diag(re`^error parsing comment directives: conflicting directives$`)

	//exhaustive:ignore
	var (
		//exhaustive:enforce
		_ = map[t1]bool{x0: true} //@ diag(re`^error parsing comment directives: conflicting directives$`)
		_ = map[t1]bool{x1: true}
	)

	//exhaustive:enforce
	var (
		//exhaustive:ignore
		_ = map[t1]bool{x0: true} //@ diag(re`^error parsing comment directives: conflicting directives$`)
		_ = map[t1]bool{x1: true} //@ diag(re`^missing keys in map literal: x0$`)
	)

	//exhaustive:enforce
	_ = map[int]bool{0: true} //@ diag(re`^enforce directive present and map literal not checked: key type is not an enumerated type$`)

	_ = map[t1]bool{ //@ diag(re`^missing keys in map literal: x1$`)
		x0: true,
	}

	//exhaustive:ignore
	_ = map[t1]bool{
		x0: true,
	}

	//exhaustive:enforce
	_ = map[t1]bool{ //@ diag(re`^missing keys in map literal: x1$`)
		x0: true,
	}

	//exhaustive:ignore
	_ = map[t1]map[t1]bool{
		//exhaustive:enforce
		x0: {
			x1: true,
		},
	}

	//exhaustive:enforce
	_ = map[t1]map[t1]bool{ //@ diag(re`^missing keys in map literal: x1$`)
		//exhaustive:ignore
		x0: { //@ diag(re`^missing keys in map literal: x0$`)
			x1: true,
		},
	}
}
