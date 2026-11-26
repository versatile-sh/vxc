package perfsprint

import (
	"errors"
	"fmt"
)

func A(i int, s string, b bool, err error, u uint) {
	_ = fmt.Sprintf("%d", i) // want "integer-format: fmt.Sprintf can be replaced with faster strconv.Itoa"
	_ = fmt.Sprintf("%s", s) // want "string-format: fmt.Sprintf can be replaced with just using the string"
	_ = fmt.Sprintf("%t", b) // want "bool-format: fmt.Sprintf can be replaced with faster strconv.FormatBool"
	_ = fmt.Sprintf("%s", err)
	_ = fmt.Errorf("static")  // want "error-format: fmt.Errorf can be replaced with errors.New"
	_ = fmt.Sprintf("x" + s)  // want "string-format"
	_ = fmt.Sprintf("a%s", s) // want "string-format: fmt.Sprintf can be replaced with string concatenation"
	_ = fmt.Sprintf("%d", u)  // want "integer-format"
	_ = errors.New("x")
}
