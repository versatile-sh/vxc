package shapes

import (
	"bytes"
	"strings"
)

const zero = 0

type count int

func shapes(n int, s string, b []byte) {
	strings.Replace(s, "a", "b", 0)
	strings.Replace(s, "a", "b", zero)
	strings.Replace(s, "a", "b", -1)
	strings.Replace(s, "a", "b", n)
	strings.Replace(s, "a", "b", int(count(0)))
	bytes.Replace(b, []byte("a"), []byte("b"), 0)
	defer strings.Replace(s, "a", "b", 0)
	go bytes.Replace(b, nil, nil, 0)
	func() {
		strings.Replace(s, "a", "b", 0)
	}()
	f := strings.Replace
	f(s, "a", "b", 0)
	for i := range 3 {
		strings.Replace(s, "a", "b", i)
	}
	m := 0
	if n > 1 {
		m = 1
	}
	strings.Replace(s, "a", "b", m)
}
