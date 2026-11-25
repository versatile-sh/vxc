package m

func Sum(a, b int) int {
	return a + b
}

func Skip() (_ int, _ error) {
	return 0, nil
}

type Reader interface {
	Read() (n int, err error)
}

type Fn func() (n int)
