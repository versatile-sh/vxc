package iotaonly

type Mode int

const (
	M0 Mode = iota
	M1
	M2
)

const (
	N0 Mode = 10
	N1 Mode = 11
)

func Use(m Mode) {
	switch m {
	case M0:
	}
}
