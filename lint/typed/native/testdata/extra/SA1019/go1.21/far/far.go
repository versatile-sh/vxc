package far

import "example.com/mid"

func far() {
	_ = mid.V.F
	_ = mid.V.Kept
	mid.Get().M()
	mid.Get().DP()
	mid.Iface().Old()
	mid.Iface().New()
	var w mid.Wrap
	_ = w.F
	_ = w.T.A
	w.M()
	_ = mid.Box().Count
	_ = mid.Box().Value
	_ = mid.Box().Get()
}
