package main

import (
	"log/slog"
	"net/http"
)

func handler(r *http.Request) {
	logger := slog.Default()

	// Exact pattern from issue #1622, but for Logger - must not trigger G706.
	logger.Error("request failed", "err", "some err", "uri", r.RequestURI)
}
