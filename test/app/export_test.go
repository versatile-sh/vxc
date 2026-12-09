package app

import (
	"context"
	"time"
)

func noNote(error) string { return "" }

// ShortenKill sets the grace before a test binary past its timeout is quit and before it is killed, and returns the restore.
func ShortenKill(quit, kill time.Duration) func() {
	q, k := quitGrace, killGrace
	quitGrace, killGrace = quit, kill
	return func() { quitGrace, killGrace = q, k }
}

// WatchGoTest returns a context that records why each go test the run spawns was needed, and the reader of those reasons.
func WatchGoTest(ctx context.Context) (context.Context, func() []string) {
	l := &goTestLog{}
	return context.WithValue(ctx, goTestKey{}, l), func() []string {
		l.mu.Lock()
		defer l.mu.Unlock()
		return append([]string(nil), l.reasons...)
	}
}

// ConverterStarts counts the test2json processes the runs of this process have started.
func ConverterStarts() int64 { return test2jsonStarts.Load() }
