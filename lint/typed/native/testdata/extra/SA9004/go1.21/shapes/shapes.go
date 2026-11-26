package shapes

type Enum int

const (
	A Enum = 1
	B      = 2
	C      = 3
)

const (
	D Enum = 1
	E      = 2

	F = 3
	G = 4
)

const (
	H Enum = iota
	I
	J
)

const (
	K Enum = -1
	L      = -2
	M      = +3
)

const (
	N Enum = 1
	O      = (2)
)

const (
	P Enum = 1
	Q Enum = 2
	R      = 3
)

const (
	S float64 = 1.5
	T         = "x"
)

const (
	U Enum = 1
	V      = 'v'
	W      = 2.0
)

const (
	X, Y Enum = 1, 2
	Z         = 3
)

const (
	AA Enum = 1 // first
	BB      = 2 // second
	CC      = 3 /* third */
)

const (
	DD Enum = 1
	// comment
	EE = 2
)

const (
	FF Enum = 1
	GG      = 2 + 3
)

const (
	HH Enum = 1
	II      = -(2)
)

const (
	JJ uint8 = 1
	KK       = 300
)

const LL Enum = 1

func local() {
	const (
		MM Enum = 1
		NN      = 2
	)
	_, _ = MM, NN
}

var (
	OO Enum = 1
	PP      = 2
)

const (
	QQ = 1
	RR = 2
)

const (
	SS string = "a"
	TT        = "b"
)

const (
	UU Enum = 1
	VV      = 2
	WW      = XX
	XX      = 4
)

const (
	YY bool = true
	ZZ      = false
)
