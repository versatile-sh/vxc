package transactions

import (
	"context"

	"github.com/arangodb/go-driver/v2/arangodb"
)

func missingOptions(ctx context.Context, db arangodb.Database) error {
	_, err := db.BeginTransaction(ctx, arangodb.TransactionCollections{Write: []string{"users"}}, &arangodb.BeginTransactionOptions{LockTimeout: 5})
	return err
}

func nilOptions(ctx context.Context, db arangodb.Database) error {
	_, err := db.BeginTransaction(ctx, arangodb.TransactionCollections{Write: []string{"users"}}, nil)
	return err
}

func explicitOptions(ctx context.Context, db arangodb.Database) error {
	_, err := db.BeginTransaction(ctx, arangodb.TransactionCollections{Write: []string{"users"}}, &arangodb.BeginTransactionOptions{AllowImplicit: true})
	return err
}

func variableOptions(ctx context.Context, db arangodb.Database) error {
	opts := &arangodb.BeginTransactionOptions{AllowImplicit: true}
	_, err := db.BeginTransaction(ctx, arangodb.TransactionCollections{Read: []string{"users"}}, opts)
	return err
}
