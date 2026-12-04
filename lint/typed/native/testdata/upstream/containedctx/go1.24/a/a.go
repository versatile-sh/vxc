package a

import "context"

type Holder struct {
	ctx  context.Context //@ diag("found a struct that contains a context.Context field")
	name string
}

type Embedded struct {
	context.Context //@ diag("found a struct that contains a context.Context field")
}

type Plain struct {
	name string
}

type Empty struct{}

type Nested struct {
	inner struct {
		ctx context.Context //@ diag("found a struct that contains a context.Context field")
	}
}

type Pointer struct {
	ctx *context.Context
}
