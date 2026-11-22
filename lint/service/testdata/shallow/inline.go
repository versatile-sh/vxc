package p

// Work has comments of every kind.
func Work() {
	// lead
	x := 1 // trail
	/* block */
	g(x /* arg */, 2 /* other */)
	//go:noinline
	{ // open
	}
}

// Long has a doc comment
// of three
// lines.
func Long() {}

func Undocumented() {}

func init() {}

type T struct {
	A int // field
}

func (T) M() {
	type local struct {
		B int /* inner */
	}
}
