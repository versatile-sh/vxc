package p

func F() {
	func() {
		// inner
	}()
	{ // lead
	}
}
