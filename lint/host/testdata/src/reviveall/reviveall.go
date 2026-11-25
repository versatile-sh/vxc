// Package reviveall runs every revive rule.
package reviveall

func g() int {
	return 7 // want `add-constant: avoid magic numbers like '7', create a named constant for it` `line-length-limit: line is`
}

var _ = g
