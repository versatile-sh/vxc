package exhaustivefx

type Color int

const (
	Red Color = iota
	Green
	Blue
	Skip
)

type Shape interface{ s() }

type Sq struct{}
type Ci struct{}

func (Sq) s() {}
func (Ci) s() {}

type Mode string

const (
	ModeA Mode = "a"
	ModeB Mode = "b"
)

func plain(c Color) {
	switch c {
	case Red:
	}
}

func withDefault(c Color) {
	switch c {
	case Red:
	default:
	}
}

func complete(c Color) {
	switch c {
	case Red, Green, Blue, Skip:
	}
}

func completeNoDefault(c Color) {
	switch c {
	case Red, Green, Blue, Skip:
	}
}

func completeDefault(c Color) {
	switch c {
	case Red, Green, Blue, Skip:
	default:
	}
}

func mode(m Mode) {
	switch m {
	case ModeA:
	}
}

func ignoreMember(c Color) {
	switch c {
	case Red, Green, Blue:
	}
}

func inner() {
	type Local int
	const (
		L1 Local = iota
		L2
	)
	var l Local
	switch l {
	case L1:
	}
}

//exhaustive:enforce
func enforcedSwitch(c Color) {
	//exhaustive:enforce
	switch c {
	case Red:
	}
}

func enforceSwitchOnly(c Color) {
	//exhaustive:enforce
	switch c {
	case Red:
	}
	switch c {
	case Green:
	}
}

func maps() {
	_ = map[Color]string{Red: "r"}
	//exhaustive:enforce
	_ = map[Color]string{Green: "g"}
}

func types(s Shape) {
	switch s.(type) {
	case Sq:
	}
}

func typesNil(s Shape) {
	switch s.(type) {
	case Sq, Ci:
	}
}

//exhaustive:ignore
func ignoredFn(c Color) {
	//exhaustive:ignore
	switch c {
	case Red:
	}
}

func defrequire(c Color) {
	//exhaustive:enforce-default-case-required
	switch c {
	case Red, Green, Blue, Skip:
	}
}
