package interfacebloat

type Big interface { // want "the interface has more than 10 methods: 11"
	A()
	B()
	C()
	D()
	E()
	F()
	G()
	H()
	I()
	J()
	K()
}

type Small interface {
	A()
	B()
}
