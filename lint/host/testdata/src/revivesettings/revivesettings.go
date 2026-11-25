// Package revivesettings exercises the revive settings.
package revivesettings

import "errors"

var ErrBad = errors.New("Bad thing.") // want `exported: exported var ErrBad should have comment or be unexported` `error-strings: error strings should not be capitalized`

func f(a, b, c, d, e int) int { return a + b + c + d + e } // want `argument-limit: maximum number of arguments per function exceeded; max 2 but got 5`

func g() int {
	if_value := 1
	return if_value
}

/* want `specify-disable-reason: reason of lint disabling not found` */ //revive:disable-next-line
func h(a int) int                                                       { return a }

var _, _, _ = f, g, h
