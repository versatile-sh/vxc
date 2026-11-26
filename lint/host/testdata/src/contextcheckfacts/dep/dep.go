package dep

import "context"

func use(ctx context.Context) {}

func Remote() {
	use(context.TODO())
}
