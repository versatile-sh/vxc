package bitwise

type Perm int

const (
	Read Perm = 1 << iota
	Write
	Exec
)

const (
	Low  Perm = 1
	High Perm = 2
)

func Use(p Perm) {
	switch p {
	case Low:
	}
	switch p {
	case Read:
	}
}
