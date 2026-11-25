package revive // want `package-comments: should have a package comment`

import "errors"

func Exported() {} // want `exported: exported function Exported should have comment or be unexported`

// ErrBad is bad.
var ErrBad = errors.New("Bad thing.") // want `error-strings: error strings should not be capitalized or end with punctuation or a newline`

func g() int {
	if_value := 1 // want `var-naming: don't use underscores in Go names; var if_value should be ifValue`
	return if_value
}

func f(a, b, c, d, e int) int { return a + b + c + d + e }

var _ = f

var _ = g
