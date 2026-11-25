package shapes

const (
	yes = true
	no  = false
)

type s struct{ b bool }

func f() bool { return true }

func shapes(x, y bool, ch chan bool, m map[int]bool, v s, p *s, list []int) {
	for {
	}
	for true {
	}
	for x {
	}
	for yes {
	}
	for no {
	}
	for !x {
	}
	for x == y {
	}
	for f() {
	}
	for <-ch {
	}
	for m[1] {
	}
	for v.b {
	}
	for p.b {
	}
	for len(list) > 0 {
	}
	for func() bool { return true }() {
	}
	for i := 0; ; {
		_ = i
	}
	for i := 0; i < 1; i++ {
	}
	for x && !no {
	}
	for {
		// a comment
	}
	for x {
		_ = y
	}
	go func() {
		for {
		}
	}()
	for x != (y) {
	}
	for any(x).(bool) {
	}
	for *(&x) {
	}
}
