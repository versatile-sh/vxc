package lib

import "math/rand"

var R = rand.New(rand.NewSource(1))

type Holder struct{ *rand.Rand }
