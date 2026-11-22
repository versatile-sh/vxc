package extras

import (
	. "time"
	clk "time"
)

var a = clk.Now() // want `time.Now`

var b = Since // want `time.Since`

var c = Until(Time{}) // want `time.Until`

type d struct{ Now int }

var e = d{Now: 1}
