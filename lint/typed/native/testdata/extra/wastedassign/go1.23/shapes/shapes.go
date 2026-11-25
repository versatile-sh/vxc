package shapes

import (
	"errors"
	"fmt"
	"iter"
	"os"

	"example.com/lib"
	. "example.com/lib"
)

type point struct{ x, y int }

func imported() int {
	o := Make()
	n := o.Value()
	n = Default
	o.Bump()
	n = lib.Default
	ok := Generic(1, 2)
	ok = Generic("a", "b")
	fmt.Println(ok)
	v, err := Pair()
	v, err = Pair()
	if err != nil {
		return 0
	}
	return v + n
}

func structs() point {
	p := point{1, 2}
	p = point{3, 4}
	var arr [3]int
	arr = [3]int{1, 2, 3}
	arr[0] = 5
	q := point{}
	q.x = 1
	_ = q
	return p
}

func swap(a, b int) (int, int) {
	a, b = b, a
	a = 0
	return a, b
}

func named() (n int, err error) {
	n = 1
	err = errors.New("x")
	n = 2
	return
}

func deferred() (err error) {
	x := 1
	defer func() {
		x = 2
		err = fmt.Errorf("%d", x)
		x = 3
	}()
	x = 4
	return nil
}

func nested() func() int {
	return func() int {
		y := 1
		_ = y
		inner := func() int {
			z := 1
			z = 2
			return z
		}
		y = inner()
		y = 3
		return 0
	}
}

func address() int {
	a := 1
	p := &a
	a = 2
	return *p
}

func labels(xs []int) int {
	total := 0
	last := 0
	_ = last
outer:
	for _, x := range xs {
		for i := 0; i < x; i++ {
			last = i
			if i == 3 {
				continue outer
			}
			if i == 5 {
				break outer
			}
			total += i
		}
	}
	last = -1
	return total
}

func jumps(n int) int {
	i := 0
loop:
	if i < n {
		i++
		goto loop
	}
	i = 9
	return n
}

func selects(c chan int, d chan string) string {
	s := "a"
	_ = s
	select {
	case v := <-c:
		s = fmt.Sprint(v)
	case s = <-d:
	default:
		s = "c"
	}
	s = "d"
	return ""
}

func switches(n int) int {
	r := 0
	switch {
	case n > 1:
		r = 1
		fallthrough
	case n > 0:
		r = 2
	default:
		r = 3
	}
	return r
}

func types(v any) int {
	k := 0
	_ = k
	switch t := v.(type) {
	case int:
		k = t
	}
	k = 1
	switch v.(type) {
	case string:
		k = 2
	}
	return 0
}

func panics() {
	x := 1
	x = 2
	panic(x)
}

func ranges() int {
	s := 0
	_ = s
	for i := range 10 {
		s = i
	}
	for k, v := range map[string]int{"a": 1} {
		s = len(k) + v
	}
	s = 0
	return 1
}

func seq() iter.Seq[int] {
	return func(yield func(int) bool) {
		for i := 0; i < 3; i++ {
			if !yield(i) {
				return
			}
		}
	}
}

func rangeFunc() int {
	last := 0
	_ = last
	for v := range seq() {
		last = v
		if v == 1 {
			break
		}
	}
	last = 7
	return 0
}

func generic[T any](v T) T {
	var zero T
	zero = v
	zero = v
	return zero
}

func blankUse() {
	x := 1
	_ = x
	x = 2
	_ = 3
}

func compound(n int) int {
	n += 1
	n -= 2
	n *= 3
	n++
	return 0
}

func init() {
	a := 1
	a = 2
	_ = a
}

func init() {
	b := os.Args
	_ = b
	b = nil
}

func _() {
	c := 1
	_ = c
	c = 2
}

type recv struct{ n int }

func (r recv) value() int {
	r.n = 1
	r = recv{}
	return 0
}

func (r *recv) pointer() {
	r = nil
}

func closures() func() {
	count := 0
	return func() {
		count++
		count = 5
	}
}

func multi() (int, string) {
	a, b := 1, "x"
	a, b = 2, "y"
	return a, b
}

func pointers() *int {
	p := new(int)
	p = new(int)
	*p = 3
	return p
}

func conversions(xs []byte) string {
	s := string(xs)
	_ = s
	s = "x"
	return string(xs)
}

func mapsAndSlices() {
	m := map[string]int{}
	m["a"] = 1
	m = nil
	sl := []int{1}
	sl[0] = 2
	sl = append(sl, 1)
}

func pct() {
	pct100 := 1
	_ = pct100
	pct100 = 2
}

func loopForever() {
	x := 0
	_ = x
	for {
		x = 1
	}
}

func goroutine() {
	done := false
	_ = done
	go func() {
		done = true
	}()
	done = false
}
