package shapes

import (
	"errors"
	e "errors"
	"fmt"

	fake "example.com/errors"
)

type maker struct{}

func (maker) New(string) error { return nil }

var m maker

var (
	ErrGood    = errors.New("good")
	errGood    = errors.New("good")
	Bad        = errors.New("bad")
	bad        = errors.New("bad")
	Renamed    = e.New("renamed")
	Formatted  = fmt.Errorf("formatted")
	Paren      = (errors.New("paren"))
	ParenFun   = (errors.New)("paren fun")
	Fake       = fake.New("fake")
	Method     = m.New("method")
	Errorlike  = errors.New("errorlike")
	ErrorsNew  = errors.Join(nil)
	A, B       = errors.New("a"), fmt.Errorf("b")
	C, D       = pair()
	errx, Errx = errors.New("x"), errors.New("y")
)

var Typed error = errors.New("typed")

var _ = errors.New("blank")

const constant = "x"

func pair() (error, error) { return nil, nil }

func local() {
	var Local = errors.New("local")
	_ = Local
}
