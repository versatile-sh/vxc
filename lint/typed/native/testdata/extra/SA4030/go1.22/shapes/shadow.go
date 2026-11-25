package shapes

type randLike struct{}

func (randLike) Intn(n int) int { return n }

func shadowed() {
	rand := randLike{}
	_ = rand.Intn(1)
}
