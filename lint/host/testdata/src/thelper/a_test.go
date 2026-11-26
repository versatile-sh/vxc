package thelper

import "testing"

func helperT(i int, x *testing.T) { // want `parameter \*testing.T should be the first or after context.Context` `parameter \*testing.T should have name t` `test helper function should start from t.Helper\(\)`
	_ = i
}

func helperB(i int, x *testing.B) { // want `parameter \*testing.B should be the first or after context.Context` `parameter \*testing.B should have name b` `test helper function should start from b.Helper\(\)`
	_ = i
}

func TestA(t *testing.T) {
	helperT(1, t)
}

func BenchmarkA(b *testing.B) {
	helperB(1, b)
}
