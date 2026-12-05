package bpgx

import (
	"context"

	"github.com/jackc/pgx/v5"
)

func F(ctx context.Context, c *pgx.Conn) error {
	_, err := c.Query(ctx, "SELECT * FROM users")
	return err
}
