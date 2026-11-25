package shapes

import (
	"io"
	"os"
)

type T struct{ f *os.File }

type error2 interface{ Error() string }

func open() (*os.File, error)          { return nil, nil }
func three() (*os.File, int, error)    { return nil, 0, nil }
func other() (*os.File, error2)        { return nil, nil }
func noErr() (*os.File, bool)          { return nil, false }
func holder() (T, error)               { return T{}, nil }
func closer() (io.ReadCloser, error)   { return nil, nil }
func value() (f *os.File, err error)   { return }
func generic[C io.Closer]() (C, error) { var c C; return c, nil }

func defers() {
	f, err := os.Open("x")
	defer f.Close()
	_ = err

	g, _ := os.Open("x")
	defer g.Close()

	h, n, err := three()
	defer h.Close()
	_, _ = n, err

	o, err2 := other()
	defer o.Close()
	_ = err2

	p, ok := noErr()
	defer p.Close()
	_ = ok

	t, err := holder()
	defer t.f.Close()

	rc, err := closer()
	defer rc.Close()

	var q *os.File
	q, err = open()
	defer q.Close()

	r, err := open()
	defer func() { r.Close() }()

	s, err := open()
	defer s.Sync()

	u, err := open()
	defer f.Close()
	_ = u

	v, err := value()
	defer (v).Close()

	w, err := (open)()
	defer w.Close()

	x, err := generic[*os.File]()
	defer x.Close()

	y, err := open()
	if err != nil {
		return
	}
	defer y.Close()
}

func last() {
	f, err := open()
	_ = err
	{
		g, err := open()
		defer g.Close()
		_ = err
	}
	defer f.Close()
}
