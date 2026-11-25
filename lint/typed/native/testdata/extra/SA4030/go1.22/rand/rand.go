package rand

func Intn(n int) int { return n }

type Rand struct{}

func (*Rand) Intn(n int) int { return n }
