package inamedparam

type I interface {
	F(int) // want "interface method F must have named param"
}
