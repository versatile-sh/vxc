package perfsprintset

import (
	"errors"
	"fmt"
)

func A(i int, s string, b bool, err error, u uint) {
	_ = fmt.Sprintf("%d", i)
	_ = fmt.Sprintf("%s", s) // want "string-format: fmt.Sprintf can be replaced with just using the string"
	_ = fmt.Sprintf("%t", b)
	_ = fmt.Sprintf("%s", err) // want `error-format: fmt.Sprintf can be replaced with err.Error\(\)`
	_ = fmt.Errorf("static")
	_ = fmt.Sprintf("x" + s)
	_ = fmt.Sprintf("a%s", s)
	_ = fmt.Sprintf("%d", u)
	_ = errors.New("x")
}
