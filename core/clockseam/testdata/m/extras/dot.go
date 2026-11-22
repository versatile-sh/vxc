package extras

import . "time"

type ticker struct{}

func (ticker) Now() Time { return Time{} }

func (ticker) Since(Time) Duration { return 0 }

func Declares() {
	Now := 1
	_ = Now
	var Since = 2
	_ = Since
	for Until := range 3 {
		_ = Until
	}
	for Now, Since := range []int{} {
		_, _ = Now, Since
	}
}

func Reads() Time { return Now() } // want `time\.Now: read time`

func Elapsed(t Time) Duration { return Since(t) } // want `time\.Since: read time`
