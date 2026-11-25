package m

import "os"

func three() (int, int, int)          { return 1, 2, 3 }
func four() (int, int, int, int)      { return 1, 2, 3, 4 }
func five() (int, int, int, int, int) { return 1, 2, 3, 4, 5 }

type S struct{ a, b, c int }

func Counts() {
	x := 1
	_ = x
	_, _ = three2()
	a, _, _ := three()
	_, _, _ = three()
	_, _, _, _ = four()
	_, _, _, _, _ = five()
	a, b, c := three()
	_, _, _ = a, b, c
}

func three2() (int, int) { return 1, 2 }

func Declarations() {
	a, _, _, _ := four()
	_, b, _, _ := four()
	_, _, c, _ := four()
	_, _, _, d := four()
	_, _, _, _ = a, b, c, d
}

func Targets(s *S, m map[string]int, p *int, arr [4]int) {
	s.a, _, _, _ = four()
	m["k"], _, _, _ = four()
	*p, _, _, _ = four()
	arr[0], _, _, _ = four()
	(*p), _, _, _ = four()
	s.a, s.b, _, _ = four()
}

func CommaOk(m map[string]int, c chan int, i any) {
	_, _ = m["k"]
	_, _ = <-c
	_, _ = i.(int)
	v, _ := m["k"]
	_ = v
}

func Mixed() {
	_, _, _, _ = 1, "s", os.Args, nil
	f, _ := os.Open("x")
	_ = f
	_, _, _ = os.Stdout, os.Stdin, os.Stderr
	_, _, _, _ = 1, 2, 3, 4
	_, _, _, _ = "a", nil, 'c', 1.5
}
