package deep

import "strings"

var Counter int

type Inner struct{ N int }

func (i Inner) Value() int { return i.N }

func (i *Inner) Bump() { i.N++ }

func Join(xs []string) string { return strings.Join(xs, ",") }

func Map[T, U any](xs []T, f func(T) U) []U {
	out := make([]U, 0, len(xs))
	for _, x := range xs {
		out = append(out, f(x))
	}
	return out
}
