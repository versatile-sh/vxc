package a

import (
	"errors"
	"net/http"
)

type T struct {
	A int
	B string
	C bool
}

type Opt struct {
	A int
	B string
}

type E struct{ X int }

type Pair struct {
	P int
	Q int
}

type Marked struct {
	M int
	N int
}

//exhaustruct:enforce
type Forced struct {
	F int
	G int
}

//exhaustruct:ignore
type Skipped struct {
	S int
	U int
}

type I interface{}

var one = T{A: 1} // want `a\.T is missing fields B, C`

var full = T{A: 1, B: "", C: true}

var empty = T{} // want `a\.T is missing fields A, B, C`

var emptyE = E{} // want `a\.E is missing field X`

var opt = Opt{A: 1} // want `a\.Opt is missing field B`

var pair = Pair{P: 1} // want `a\.Pair is missing field Q`

var marked = Marked{M: 1} // want `a\.Marked is missing field N`

var forced = Forced{F: 1} // want `a\.Forced is missing field G`

var skipped = Skipped{S: 1} // want `a\.Skipped is missing field U`

var anon = struct { // want `a\.<anonymous> is missing field B`
	A int
	B int
}{A: 1}

var cookie = http.Cookie{Name: "x"} // want `http\.Cookie is missing fields Value, Quoted, Path, Domain, Expires, RawExpires, MaxAge, Secure, HttpOnly, SameSite, Partitioned, Raw, Unparsed`

var _ I = Pair{} // want `a\.Pair is missing fields P, Q`

func ret() T { return T{} } // want `a\.T is missing fields A, B, C`

func retPair() Pair { return Pair{} } // want `a\.Pair is missing fields P, Q`

func retErr() (T, error) { return T{}, errors.New("x") }

func use() {
	_ = T{B: "x"} // want `a\.T is missing fields A, C`
	_ = &Opt{}    // want `a\.Opt is missing fields A, B`
}
