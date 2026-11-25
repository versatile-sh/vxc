package shapes

import (
	. "errors"
	. "fmt"
)

func dotted(n int) error {
	return New(Sprintf("%d", n))
}
