package p

import (
	"errors"
	"fmt"
	"iter"
	"maps"
	"os"
	"slices"
	"strings"
	"sync"

	"example.com/exit"
)

type Number interface {
	~int | ~int64 | ~float64
}

func Sum[T Number](xs []T) T {
	var s T
	for _, x := range xs {
		s += x
	}
	return s
}

type Pair[K comparable, V any] struct {
	Key K
	Val V
}

func (p Pair[K, V]) Swap() Pair[K, V] { return p }

func Pairs[K comparable, V any](m map[K]V) iter.Seq[Pair[K, V]] {
	return func(yield func(Pair[K, V]) bool) {
		for k, v := range m {
			if !yield(Pair[K, V]{k, v}) {
				return
			}
		}
	}
}

func useGenerics() (int, float64) {
	total := 0
	for p := range Pairs(map[string]int{"a": 1, "b": 2}) {
		total += p.Swap().Val
	}
	return Sum([]int{1, 2, total}), Sum([]float64{1.5})
}

func rangeFunc(seq iter.Seq2[int, string]) (n int) {
	defer func() {
		if r := recover(); r != nil {
			n = -1
		}
	}()
	for i, s := range seq {
		if s == "" {
			continue
		}
		if i > 10 {
			break
		}
		n += len(s)
	}
	for i := range 3 {
		n += i
	}
	return n
}

func closures(xs []int) []func() int {
	var out []func() int
	for i, x := range xs {
		out = append(out, func() int { return i + x })
	}
	counter := 0
	inc := func() { counter++ }
	inc()
	go inc()
	defer inc()
	return out
}

func deferInLoop(names []string) {
	var mu sync.Mutex
	for _, n := range names {
		mu.Lock()
		defer mu.Unlock()
		fmt.Println(n)
	}
}

func noReturn(err error, l *exit.Logger) int {
	if err != nil {
		exit.Die("failed: %v", err)
	}
	if errors.Is(err, os.ErrNotExist) {
		l.Fatal("missing")
		return 1
	}
	if err == nil {
		exit.Fail(err)
	}
	os.Exit(2)
	return 3
}

func switches(v any, n int) string {
	switch x := v.(type) {
	case int:
		return fmt.Sprint(x + n)
	case string, []byte:
		return fmt.Sprint(x)
	case error:
		return x.Error()
	case nil:
		return "nil"
	}
	switch n {
	case 1, 2:
		return "small"
	case 3:
		fallthrough
	case 4:
		return "medium"
	default:
	}
	switch {
	case n < 0:
		return "negative"
	}
	return ""
}

func selects(a, b chan int, done <-chan struct{}) (int, error) {
	for {
		select {
		case x, ok := <-a:
			if !ok {
				a = nil
				continue
			}
			return x, nil
		case b <- 1:
		case <-done:
			return 0, errors.New("done")
		}
	}
}

func gotos(n int) int {
	i := 0
loop:
	if i < n {
		i++
		goto loop
	}
outer:
	for j := 0; j < n; j++ {
		for k := 0; k < n; k++ {
			if k == j {
				continue outer
			}
			if k > j {
				break outer
			}
		}
	}
	return i
}

type T struct {
	A    int
	B    [4]byte
	C    map[string][]int
	next *T
}

func (t *T) Walk() int {
	n := 0
	for c := t; c != nil; c = c.next {
		n += c.A
	}
	return n
}

func (t T) Value() T { return t }

func literals() any {
	arr := [...]int{1, 2, 5: 3}
	s := arr[1:3:4]
	t := T{A: 1, B: [4]byte{2: 'x'}, C: map[string][]int{"a": s}}
	m := maps.Clone(t.C)
	keys := slices.Sorted(maps.Keys(m))
	f := t.Walk
	g := (*T).Walk
	h := T.Value
	_ = h
	var iface interface{ Walk() int } = &t
	p := [2]int(s[:2])
	_ = p
	b := strings.Builder{}
	b.WriteString("x")
	return []any{arr, keys, f(), g(&t), iface.Walk(), b.String(), complex(1, 2), 1 << 70 >> 68}
}

func errorsAndShadow(path string) (err error) {
	f, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("open: %w", err)
	}
	defer func() {
		if cerr := f.Close(); cerr != nil && err == nil {
			err = cerr
		}
	}()
	if x, err := f.Stat(); err == nil {
		_ = x.Size()
	}
	return nil
}

var global = func() int { return len(os.Args) }()

func init() {
	global++
}
