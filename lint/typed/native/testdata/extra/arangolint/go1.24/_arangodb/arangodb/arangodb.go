package arangodb

import "context"

type TransactionCollections struct {
	Read  []string
	Write []string
}

type BeginTransactionOptions struct {
	AllowImplicit bool
	LockTimeout   int
}

type Cursor interface {
	Close() error
}

type Transaction interface {
	Query(ctx context.Context, query string, bindVars map[string]any) (Cursor, error)
	Commit(ctx context.Context) error
}

type Database interface {
	Query(ctx context.Context, query string, bindVars map[string]any) (Cursor, error)
	QueryBatch(ctx context.Context, query string, bindVars map[string]any) (Cursor, error)
	ValidateQuery(ctx context.Context, query string) error
	ExplainQuery(ctx context.Context, query string, bindVars map[string]any) error
	BeginTransaction(ctx context.Context, cols TransactionCollections, opts *BeginTransactionOptions) (Transaction, error)
}
