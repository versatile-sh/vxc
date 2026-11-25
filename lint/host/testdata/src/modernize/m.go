package modernize

func F(x interface{}) int { // want `any: interface\{\} can be replaced by any`
	n := 0
	for i := 0; i < 10; i++ { // want `rangeint: for loop can be modernized using range over int`
		n += i
	}
	return n
}

func G(s []int, v int) bool {
	for _, x := range s { // want `slicescontains: Loop can be simplified using slices.Contains`
		if x == v {
			return true
		}
	}
	return false
}
