package ineffassignescaping

import "errors"

func g() error { return errors.New("x") }

func use(p *error) {}

func F() {
	var err error
	use(&err)
	err = g() // want "ineffectual assignment to err"
	err = g()
	_ = err
}
