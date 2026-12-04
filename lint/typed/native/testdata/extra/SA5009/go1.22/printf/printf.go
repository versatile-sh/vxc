package printf

import (
	"errors"
	"fmt"
	"os"
	"unsafe"
)

type formatter struct{}

func (formatter) Format(fmt.State, rune) {}

type stringer struct{}

func (stringer) String() string { return "" }

type badFormat struct{}

func (badFormat) Format(fmt.State) {}

type node struct {
	next *node
	val  int
}

type list []list

type pair struct {
	a string
	b []byte
}

type nested struct {
	p pair
	m map[string]int
	c chan int
}

type bytesLike []byte

func generic[T any, N ~int](t T, n N) {
	fmt.Printf("%d", t)
	fmt.Printf("%d", n)
	fmt.Printf("%s", n)
}

func calls(args []any, err error, p *int, s fmt.Stringer) {
	fmt.Printf("%d", "s")
	fmt.Printf("%s", 1)
	fmt.Printf("%d", formatter{})
	fmt.Printf("%d", badFormat{})
	fmt.Printf("%d", stringer{})
	fmt.Printf("%s", stringer{})
	fmt.Printf("%s", &stringer{})
	fmt.Printf("%s", err)
	fmt.Printf("%s", s)
	fmt.Printf("%d", &node{})
	fmt.Printf("%v", node{})
	fmt.Printf("%x", &node{})
	fmt.Printf("%s", node{})
	fmt.Printf("%s", list{})
	fmt.Printf("%s", pair{})
	fmt.Printf("%s", nested{})
	fmt.Printf("%d", nested{})
	fmt.Printf("%p", p)
	fmt.Printf("%p", 1)
	fmt.Printf("%p", []int{})
	fmt.Printf("%p", map[int]int{})
	fmt.Printf("%d", unsafe.Pointer(p))
	fmt.Printf("%x", make(chan int))
	fmt.Printf("%t", 1)
	fmt.Printf("%t", true)
	fmt.Printf("%f", 1)
	fmt.Printf("%g", 1i)
	fmt.Printf("%c", 'x')
	fmt.Printf("%q", 1)
	fmt.Printf("%q", 1.5)
	fmt.Printf("%U", "x")
	fmt.Printf("%s", bytesLike{})
	fmt.Printf("%s", [3]byte{})
	fmt.Printf("%x", []string{})
	fmt.Printf("%T", nil)
	fmt.Printf("%y", 1)
	fmt.Printf("%!", 1)
	fmt.Printf("%")
	fmt.Printf("%d %d", 1)
	fmt.Printf("%d", 1, 2)
	fmt.Printf("%[2]d %[1]d", 1, 2)
	fmt.Printf("%[3]d", 1, 2)
	fmt.Printf("%[0]d", 1)
	fmt.Printf("%*d", 1, 2)
	fmt.Printf("%*d", "x", 2)
	fmt.Printf("%[2]*[1]d", 1, 2)
	fmt.Printf("%[0]*d", 1, 2)
	fmt.Printf("%[5]*d", 1, 2)
	fmt.Printf("%.*f", 2, 1.5)
	fmt.Printf("%6.f %-+# 0d %%", 1.5, 2)
	fmt.Printf("%d", args...)
	fmt.Printf("%d")
	fmt.Printf("no verbs", 1)
	fmt.Sprintf("%s", 1)
	fmt.Fprintf(os.Stdout, "%d", "x")
	fmt.Errorf("%w", err)
	fmt.Errorf("%w", 1)
	fmt.Errorf("%d", errors.New(""))
	const format = "%s %s"
	fmt.Printf(format, 1)
	f := "%d"
	if p != nil {
		f = "%s"
	}
	fmt.Printf(f, 1)
	fmt.Printf("%s", (*stringer)(nil))
	fmt.Printf("%d", uintptr(1))
	fmt.Printf("%v %d", struct{ a int }{}, struct{ a string }{})
	print := fmt.Printf
	print("%d", "x")
	generic(1, 2)
}
