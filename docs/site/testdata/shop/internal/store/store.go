// Package store keeps orders.
package store

import (
	"context"
	"fmt"
	"os"
	"time"
)

// Order is one order.
type Order struct {
	ID      string
	Created time.Time
}

func init() {
	fmt.Println("store loaded")
}

// New returns an order stamped with the current time.
func New(id string) Order {
	return Order{ID: id, Created: time.Now()}
}

// DSN reads the database address.
func DSN() string {
	return os.Getenv("SHOP_DSN")
}

func Save(o Order) error {
	_ = context.Background()
	return nil
}
