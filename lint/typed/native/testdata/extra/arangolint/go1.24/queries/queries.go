package queries

import (
	"context"
	"fmt"

	"github.com/arangodb/go-driver/v2/arangodb"
)

func concatenated(ctx context.Context, db arangodb.Database, id string) error {
	_, err := db.Query(ctx, "FOR u IN users FILTER u._key == '"+id+"' RETURN u", nil)
	return err
}

func viaVariable(ctx context.Context, db arangodb.Database, id string) error {
	q := "FOR u IN users FILTER u._key == '" + id + "' RETURN u"
	_, err := db.QueryBatch(ctx, q, nil)
	return err
}

func formatted(ctx context.Context, db arangodb.Database, id string) error {
	_, err := db.Query(ctx, fmt.Sprintf("FOR u IN users FILTER u._key == '%s' RETURN u", id), nil)
	return err
}

func onTransaction(ctx context.Context, trx arangodb.Transaction, id string) error {
	_, err := trx.Query(ctx, "FOR u IN users FILTER u._key == '"+id+"' RETURN u", nil)
	return err
}

func explained(ctx context.Context, db arangodb.Database, id string) error {
	return db.ExplainQuery(ctx, "FOR u IN users FILTER u._key == '"+id+"' RETURN u", nil)
}

func bound(ctx context.Context, db arangodb.Database) error {
	_, err := db.Query(ctx, "FOR u IN users FILTER u._key == @id RETURN u", map[string]any{"id": "1"})
	return err
}

func validated(ctx context.Context, db arangodb.Database) error {
	return db.ValidateQuery(ctx, "RETURN 1")
}
