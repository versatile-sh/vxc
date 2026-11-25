package shapes

func second(o Outer, d Deep) {
	_ = o.Inner.f
	_ = take(d.Outer.Inner.f).g
}

type Left struct{ x int }

type Right struct{ x int }

type Both struct {
	Left
	Right
}

type Shadow struct {
	Left
	x int
}

type Loop struct {
	*Loop
	Left
}

func ambiguous(b Both, s Shadow, l Loop) {
	_ = b.Left.x
	_ = b.Right.x
	_ = s.Left.x
	_ = s.x
	_ = l.Loop.Left.x
	_ = l.Loop.Loop.Loop.x
	_ = l.Left.x
}
