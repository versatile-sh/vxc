package shapes

import (
	"time"
	tm "time"

	fake "example.com/time"
)

type Wrapped struct{ time.Time }

type Pointer struct{ *time.Time }

type Alias = time.Time

type Defined time.Time

func subs(t time.Time, w Wrapped, p Pointer, a Alias, d Defined, ft fake.Time) {
	_ = t.Sub(time.Now())
	_ = (t.Sub)(time.Now())
	_ = t.Sub((time.Now()))
	_ = t.Sub((time.Now)())
	_ = (&t).Sub(time.Now())
	_ = (t).Sub(time.Now())
	_ = t.Sub(tm.Now())
	_ = w.Sub(time.Now())
	_ = p.Sub(time.Now())
	_ = a.Sub(time.Now())
	_ = time.Time(d).Sub(time.Now())
	_ = time.Time.Sub(t, time.Now())
	_ = t.Sub(time.Now().Add(1))
	_ = t.Sub(t)
	_ = time.Now().Sub(t)
	_ = time.Now().Sub(time.Now())
	_ = ft.Sub(fake.Now())
	_ = t.Sub(time.Unix(0, 0))
	now := time.Now
	_ = t.Sub(now())
	f := t.Sub
	_ = f(time.Now())
	g := time.Time.Sub
	_ = g(t, time.Now())
	_ = t.Add(1).Sub(time.Now())
	_ = []time.Time{t}[0].Sub(time.Now())
}
