package main

import (
	"log/slog"
	"net/http"
)

func handler(r *http.Request) {
	// Exact pattern from issue #1622, but for Context - must not trigger G706.
	slog.ErrorContext(r.Context(), "request failed", "err", "some err", "uri", r.RequestURI)
}
