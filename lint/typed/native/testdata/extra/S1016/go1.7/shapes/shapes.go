package shapes

type A struct {
	X int `json:"x"`
}

type B struct {
	X int
}

type C struct {
	X int
}

func old(b B, c C) {
	_ = A{X: b.X}
	_ = C{X: b.X}
	_ = B{X: c.X}
}
