package shapes

import (
	"time"

	"example.com/lib"
)

type local = time.Time

type named time.Time

func compares(a, b time.Time, c lib.Alias, d lib.Defined, e named, w lib.Wrap, p *time.Time, l local) {
	_ = a == b
	_ = (a) == (b)
	_ = a != b
	_ = a == c
	_ = c == l
	_ = d == d
	_ = e == e
	_ = w.T == a
	_ = w == w
	_ = *p == a
	_ = p == p
	_ = lib.Now() == a
	_ = a.Add(time.Second) == b.Round(0)
	_ = time.Time{} == a
	_ = a ==
		b
	if a == b {
		return
	}
}
