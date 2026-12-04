package cover

import "fmt"

type Node struct{ next *Node }

func (n *Node) Walk(depth int) int {
	if n == nil || depth < 0 {
		return 0
	}
	return n.Walk(depth-1) + 1
}

func (n *Node) Total() int {
	return n.Walk(1) + n.Helper()
}

func (n *Node) Helper() int {
	return 2
}

func (n Node) Value() int { return 1 }

func Chain(a, b, c int) int {
	if a > 0 {
		return 1
	} else if b > 0 {
		return 2
	} else if c > 0 {
		return 3
	} else {
		return 4
	}
}

func Logic(a, b, c, d bool) bool {
	if (a && b) || (c && d) {
		return a && (b || c) && d
	}
	return a || b && c || d
}

func Loops(xs []int, m map[string]int) int {
	total := 0
	for i := 0; i < len(xs); i++ {
		for _, x := range xs {
			if x > i {
				continue
			}
			total += x
		}
	}
	for k, v := range m {
		_ = k
		total += v
	}
outer:
	for {
		for {
			break outer
		}
	}
	return total
}

func Labels(xs []int) int {
	n := 0
loop:
	for _, x := range xs {
		switch {
		case x > 10:
			break loop
		case x > 5:
			continue loop
		default:
			n += x
		}
	}
	return n
}

func Kinds(v any, ch chan int) int {
	switch x := v.(type) {
	case int:
		return x
	case string:
		return len(x)
	}
	select {
	case <-ch:
		return 1
	default:
		return 0
	}
}

func Closures(xs []int) func() int {
	return func() int {
		if len(xs) > 0 {
			for _, x := range xs {
				if x > 0 && func() bool { return x < 10 || x > 20 }() {
					return x
				}
			}
		}
		return 0
	}
}

func Shadow(n int) int {
	f := func(k int) int { return k }
	if n > 0 {
		f := func(k int) int { return f(k) }
		return f(n)
	}
	return f(n)
}

func Generic[T any](v T) T {
	return v
}

func UseGeneric(n int) int {
	if n > 0 {
		return Generic[int](n) + Generic(n)
	}
	return 0
}

func Recurse(n int) int {
	if n <= 0 {
		return 0
	}
	return Recurse(n-1) + 1
}

func Ping(n int) int {
	if n <= 0 {
		return 0
	}
	return Pong(n - 1)
}

func Pong(n int) int {
	if n <= 0 {
		return 0
	}
	return Ping(n - 1)
}

func PingExternal(n int) int {
	if n <= 0 {
		return 0
	}
	return PongExternal(n - 1)
}

//gocognit:ignore
func Ignored(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func init() {
	fmt.Println(Chain(1, 2, 3))
}
