package wr

import "io"

type W struct{ out io.Writer }

func (w W) Write(p []byte) (int, error) {
	p[0] = 'x'
	p = append(p, 'y')
	return w.out.Write(p)
}

type P struct{}

func (*P) Write(buf []byte) (n int, err error) {
	for i := range buf {
		buf[i] ^= 1
	}
	return len(buf), nil
}

type Copy struct{}

func (Copy) Write(p []byte) (int, error) {
	q := make([]byte, len(p))
	copy(q, p)
	q[0] = 0
	_ = append(q, p...)
	return len(p), nil
}

type Reassigned struct{}

func (Reassigned) Write(p []byte) (int, error) {
	n := len(p)
	p = p[1:]
	p[0] = 1
	return n, nil
}

type Closure struct{}

func (Closure) Write(p []byte) (int, error) {
	func() { p[0] = 0 }()
	return len(p), nil
}

type G[T any] struct{ v T }

func (g G[T]) Write(p []byte) (int, error) {
	p[1] = 2
	return len(p), nil
}

type Other struct{}

func (Other) Write(p []byte) int {
	p[0] = 0
	return 0
}

func Write(p []byte) (int, error) {
	p[0] = 0
	return 0, nil
}

type Array struct{}

func (Array) Write(p []byte) (int, error) {
	var a [4]byte
	a[0] = p[0]
	return len(p), nil
}
