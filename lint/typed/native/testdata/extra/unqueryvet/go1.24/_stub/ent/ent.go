// Package ent is a type-checking stub of entgo.io/ent for the unqueryvet fixture.
package ent

import "context"

type Client struct{}

type Query struct{}

func (c *Client) Query() *Query { return &Query{} }

func (q *Query) Select(columns ...string) *Query { return q }

func (q *Query) All(ctx context.Context) ([]int, error) { return nil, nil }

func (c *Client) All(ctx context.Context) *Client { return c }
