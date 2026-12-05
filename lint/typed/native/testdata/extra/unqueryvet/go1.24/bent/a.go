package bent

import (
	"context"

	"entgo.io/ent"
)

func F(ctx context.Context, c *ent.Client) {
	_, _ = c.Query().All(ctx)
	_ = c.All(ctx).Query()
}
