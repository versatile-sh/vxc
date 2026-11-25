package shapes

import (
	"fmt"
	"io"
)

type I interface{ M() }

type J = I

type K I

type W interface{ io.Writer }

func use(...interface{}) {}

func asserts(e interface{}, a any, err error, i I, j J, k K, w io.Writer, ww W, n int, m interface{ M() }) {
	_ = e.(interface{})
	_ = e.(any)
	_ = a.(interface{})
	_ = err.(error)
	_ = i.(I)
	_ = i.(J)
	_ = j.(I)
	_ = i.(K)
	_ = k.(I)
	_ = i.(interface{ M() })
	_ = m.(interface{ M() })
	_ = w.(io.Writer)
	_ = w.(W)
	_ = ww.(interface{ io.Writer })
	_ = w.(fmt.Stringer)
	_ = e.(int)
	_ = err.(fmt.Stringer)
	_ = (err).(error)
	_ = err.((error))
	_, _ = err.(error)
	if v, ok := err.(error); ok {
		use(v)
	}
	switch e.(type) {
	case interface{}:
	}
	_ = interface{}(n).(interface{})
	_ = io.Writer(nil).(io.Writer)
	use(n)
}

func generic[T interface{ M() }](t T, i I) {
	_ = any(t).(any)
	_ = i.(interface{ M() })
}
