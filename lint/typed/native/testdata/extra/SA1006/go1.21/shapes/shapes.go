package shapes

import (
	"fmt"
	f "fmt"
	"io"
	"log"
	"testing"
)

const format = "x"

type wrapper struct {
	*testing.T
	*log.Logger
}

type tb interface{ testing.TB }

func two() (string, int) { return "", 0 }

func one() string { return "" }

func generic[T any]() string { return "" }

type holder struct{ s string }

func prints(s string, w io.Writer, t *testing.T, b *testing.B, x testing.TB, y tb, l *log.Logger, wr wrapper, h holder) {
	fmt.Printf(s)
	fmt.Printf((s))
	(fmt.Printf)(s)
	f.Printf(s)
	fmt.Sprintf(s)
	_ = fmt.Errorf(s)
	fmt.Fprintf(w, s)
	fmt.Fprintf(w, (s))
	fmt.Printf(format)
	fmt.Printf("x")
	fmt.Printf(h.s)
	fmt.Printf(one())
	fmt.Printf(two())
	fmt.Printf(generic[int]())
	fmt.Printf(s, 1)
	p := fmt.Printf
	p(s)
	log.Printf(s)
	log.Fatalf(s)
	log.Panicf(s)
	l.Printf(s)
	(*log.Logger).Printf(l, s)
	t.Logf(s)
	t.Errorf(s)
	t.Fatalf(s)
	t.Skipf(s)
	b.Logf(s)
	x.Logf(s)
	x.Errorf(s)
	x.Fatalf(s)
	x.Skipf(s)
	y.Logf(s)
	wr.Logf(s)
	wr.Printf(s)
	(*testing.T).Logf(t, s)
	_ = func() string { return fmt.Sprintf(s) }
}

var global = fmt.Sprintf(format)
