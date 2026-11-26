package enforce

type t1 int

const (
	x0 t1 = iota
	x1
)

func f1() {
	var t t1

	switch t {
	case x0:
	}

	//exhaustive:enforce
	switch t { //@ diag(re`^missing cases in expression switch: x1$`)
	case x0:
	}
}

func g1() {
	_ = map[t1]bool{x1: true}

	//exhaustive:enforce
	_ = map[t1]bool{x0: true} //@ diag(re`^missing keys in map literal: x1$`)

	//exhaustive:enforce
	_ = map[t1]map[t1]bool{ //@ diag(re`^missing keys in map literal: x1$`)
		x0: { //@ diag(re`^missing keys in map literal: x0$`)
			x1: true,
		},
	}
}
