package shapes

import (
	"errors"
	e "errors"
	"fmt"
	f "fmt"

	fake "example.com/errors"
)

var newError = errors.New

func construct(s string, args []any, n int) {
	_ = errors.New(fmt.Sprintf("%d", n))
	_ = errors.New(fmt.Sprintf("x"))
	_ = errors.New(fmt.Sprintf(s, args...))
	_ = errors.New((fmt.Sprintf("%d", n)))
	_ = (errors.New)(fmt.Sprintf("%d", n))
	_ = errors.New((fmt.Sprintf)("%d", n))
	_ = e.New(f.Sprintf("%d", n))
	_ = errors.New(fmt.Sprint(n))
	_ = errors.New(fmt.Sprintf("%d", n) + "x")
	_ = errors.New(s)
	_ = newError(fmt.Sprintf("%d", n))
	_ = fake.New(fmt.Sprintf("%d", n))
	_ = errors.New(fmt.Sprintf(
		"%d %s",
		n,
		s,
	))
}
