package shapes

import . "regexp"

func dotted() {
	_ = MustCompile("\\d+")
	_, _ = (Compile)("\\d+")
}
