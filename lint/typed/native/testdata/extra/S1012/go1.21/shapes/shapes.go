package shapes

import (
	"time"
	clock "time"
)

type stamp struct{ time.Time }

type moment = time.Time

type defined time.Time

func (d defined) Sub(time.Time) time.Duration { return 0 }

func now() time.Time { return time.Now() }

func since(t time.Time, s stamp, d defined, pt *time.Time) time.Duration {
	_ = time.Now().Sub(t)
	_ = (time.Now()).Sub(t)
	_ = (time.Now)().Sub(t)
	_ = (time.Now().Sub)(t)
	_ = time.Now().Sub((t))
	_ = clock.Now().Sub(t)
	_ = time.Now().Sub(s.Time)
	_ = time.Now().Sub(*pt)
	_ = time.Now().Sub(time.Now())
	_ = time.Now().Sub(time.Now().Add(-time.Second))
	_ = time.Now().UTC().Sub(t)
	_ = time.Now().Add(time.Second).Sub(t)
	_ = t.Sub(time.Now())
	_ = now().Sub(t)
	_ = s.Sub(t)
	_ = d.Sub(t)
	_ = time.Now().Sub(
		t,
	)
	_ = time.Time.Sub(time.Now(), t)
	sub := time.Now().Sub
	_ = sub(t)
	f := time.Now
	_ = f().Sub(t)
	_ = time.Until(t)
	_ = time.Now().Before(t)
	defer time.Now().Sub(t)
	return time.Now().Sub(t)
}
