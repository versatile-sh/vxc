package m

func three() (int, int, int, int) { return 1, 2, 3, 4 }

func Wide() {
	a, _, _, _ := three()         // want `declaration has 3 blank identifiers`
	_, _, _, _ = three()          // want `declaration has 4 blank identifiers`
	_, b, _, _ := three()         // want `declaration has 3 blank identifiers`
	_, _, _, _, _ = a, b, 0, 0, 0 // want `declaration has 5 blank identifiers`
}
