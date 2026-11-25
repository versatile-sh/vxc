package shapes

import (
	"bytes"
	"strings"
	str "strings"

	"example.com/fakestrings"
)

var lower = strings.ToLower

type T struct{ s string }

func compares(a, b string, t T, xs []string, x, y []byte) {
	_ = strings.ToLower(a) == strings.ToLower(b)
	_ = strings.ToUpper(a) == strings.ToUpper(b)
	_ = strings.ToLower(a) != strings.ToLower(b)
	_ = strings.ToUpper(a) != strings.ToUpper(b)
	_ = strings.ToLower(a) == strings.ToUpper(b)
	_ = (strings.ToLower(a)) == (strings.ToLower(b))
	_ = (strings.ToLower)(a) == (strings.ToLower)(b)
	_ = strings.ToLower((a)) == strings.ToLower((b))
	_ = str.ToLower(a) == strings.ToLower(b)
	_ = strings.ToLower(a+b) == strings.ToLower(t.s)
	_ = strings.ToLower(xs[0]) != strings.ToLower(strings.TrimSpace(b))
	_ = strings.ToLower(a) == "x"
	_ = strings.ToLower(a) < strings.ToLower(b)
	_ = lower(a) == lower(b)
	f := strings.ToLower
	_ = f(a) == f(b)
	_ = fakestrings.ToLower(a) == fakestrings.ToLower(b)
	_ = strings.ToLower(a) == fakestrings.ToLower(b)
	_ = bytes.Equal(bytes.ToLower(x), bytes.ToLower(y))
	_ = strings.ToLower(a) == strings.ToLower(b) && a != ""
	_ = strings.ToLower(
		a,
	) == strings.ToLower(b)
	if strings.ToUpper(a) != strings.ToUpper(b) {
		return
	}
}
