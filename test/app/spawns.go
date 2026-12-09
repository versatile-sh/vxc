package app

import (
	"context"
	"sync"
)

type goTestKey struct{}

type goTestLog struct {
	mu      sync.Mutex
	reasons []string
}

func noteGoTest(ctx context.Context, reasons ...string) {
	l, ok := ctx.Value(goTestKey{}).(*goTestLog)
	if !ok {
		return
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	l.reasons = append(l.reasons, reasons...)
}
