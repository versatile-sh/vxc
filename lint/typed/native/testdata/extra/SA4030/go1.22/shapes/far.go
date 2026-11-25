package shapes

import "example.com/lib"

func far(h lib.Holder) {
	_ = lib.R.Intn(1)
	_ = h.Intn(1)
}
