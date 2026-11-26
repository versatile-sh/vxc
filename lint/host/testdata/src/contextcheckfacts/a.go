package contextcheckfacts

import (
	"context"

	"contextcheckfacts/dep"
)

func use(ctx context.Context) {}

func Local() {
	use(context.TODO())
}

func Caller(ctx context.Context) {
	Local()                   // want "Function `Local` should pass the context parameter"
	dep.Remote()              // want "Function `Remote` should pass the context parameter"
	use(context.Background()) // want "Non-inherited new context, use function like `context.WithXXX` instead"
	use(ctx)
}
