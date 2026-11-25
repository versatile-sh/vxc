package shapes

import (
	"math/rand"
	mr "math/rand"
	v2 "math/rand/v2"
	"time"

	fake "example.com/rand"
)

const one = 1

type embeds struct{ *rand.Rand }

type local struct{}

func (local) Intn(n int) int { return n }

func calls(r *rand.Rand, rv rand.Rand, r2 *v2.Rand, e embeds, f *fake.Rand) {
	_ = rand.Intn(1)
	_ = rand.Intn(0x1)
	_ = rand.Intn(+1)
	_ = rand.Intn((1))
	_ = rand.Intn(-(-1))
	_ = rand.Intn(01)
	_ = rand.Intn(2)
	_ = rand.Intn(one)
	_ = rand.Intn(1 + 0)
	_ = rand.Int31n(1)
	_ = rand.Int63n(1)
	_ = (rand.Intn)(1)
	_ = (rand.Intn)(1)
	_ = mr.Intn(1)
	_ = r.Intn(1)
	_ = r.Int31n(1)
	_ = r.Int63n(1)
	_ = rv.Intn(1)
	_ = e.Intn(1)
	_ = (*rand.Rand).Intn(r, 1)
	g := r.Intn
	_ = g(1)
	h := rand.Intn
	_ = h(1)
	_, _ = rand.Int(), rand.Perm(1)
	_ = v2.IntN(1)
	_ = v2.Int32N(1)
	_ = v2.Int64N(1)
	_ = v2.Uint32N(1)
	_ = v2.Uint64N(1)
	_ = v2.UintN(1)
	_ = v2.N(1)
	_ = v2.N[int64](1)
	_ = v2.N(time.Duration(1))
	_ = (v2.N[uint8])(1)
	_ = r2.IntN(1)
	_ = r2.Int32N(1)
	_ = r2.Int64N(1)
	_ = r2.Uint32N(1)
	_ = r2.Uint64N(1)
	_ = r2.UintN(1)
	_ = fake.Intn(1)
	_ = f.Intn(1)
	_ = local{}.Intn(1)
	_ = rand.Intn(
		1,
	)
}
