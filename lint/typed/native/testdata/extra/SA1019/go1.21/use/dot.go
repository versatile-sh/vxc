package use

import . "example.com/lib"

func dotted(t T) {
	Old()
	_ = T{F: 1}
	_ = t.F
	t.M()
	_ = V1
	var _ G1
	_ = Generic[int]{Count: 1}
}
