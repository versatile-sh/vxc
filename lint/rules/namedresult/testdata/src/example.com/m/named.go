package m

import "bytes"

func Sum(a, b int) (total int) { // want `named return "total" with type "int" found`
	total = a + b
	return
}

func Buffer() (buf *bytes.Buffer, err error) { // want `named return "buf" with type "\*bytes.Buffer" found` `named return "err" with type "error" found`
	return nil, nil
}

func Closure() {
	_ = func() (n int) { return 1 } // want `named return "n" with type "int" found`
}
