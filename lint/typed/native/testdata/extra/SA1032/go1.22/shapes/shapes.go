package shapes

import (
	"errors"
	"io"
	"io/fs"
	"os"
)

var local = errors.New("local")

type E struct{}

func (E) Error() string { return "" }

func shapes(err error, e *E) {
	errors.Is(err, fs.ErrNotExist)
	errors.Is(fs.ErrNotExist, err)
	errors.Is(io.EOF, fs.ErrNotExist)
	errors.Is(local, io.EOF)
	errors.Is(io.EOF, local)
	errors.Is(os.ErrExist, e)
	errors.Is(os.ErrExist, nil)
	errors.Is(nil, os.ErrExist)
	errors.Is(local, local)
	defer errors.Is(io.EOF, err)
	go errors.Is(io.EOF, err)
	func() {
		errors.Is(io.EOF, err)
	}()
	f := errors.Is
	f(io.EOF, err)
	x := io.EOF
	errors.Is(x, err)
	errors.Is(errors.ErrUnsupported, err)
}
