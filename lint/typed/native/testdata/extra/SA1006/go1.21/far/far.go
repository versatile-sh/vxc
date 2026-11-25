package far

import "example.com/lib"

func far(s string, h lib.Holder) {
	h.T.Logf(s)
	lib.Get().Errorf(s)
}
