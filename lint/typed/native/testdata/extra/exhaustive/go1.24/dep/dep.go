package dep

type Level int

const (
	Low Level = iota
	Mid
	High
)

type Kind string

const (
	KA Kind = "a"
	KB Kind = "b"
)

type Flag uint8

const (
	F1 Flag = 1 << iota
	F2
)

const Plain = 3

type Alias = Level
