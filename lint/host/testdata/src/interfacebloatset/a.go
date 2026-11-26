package interfacebloatset

type Two interface { // want "the interface has more than 1 methods: 2"
	A()
	B()
}
