package modernizedisable

func F(x interface{}) int {
	n := 0
	for i := 0; i < 10; i++ { // want `rangeint: for loop can be modernized using range over int`
		n += i
	}
	return n
}
