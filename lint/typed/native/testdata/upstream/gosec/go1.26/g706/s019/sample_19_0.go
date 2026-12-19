package main

import (
	"log/slog"
	"net/http"
)

func handler(r *http.Request) {
	logger := slog.Default()
	msg := r.URL.Query().Get("msg")
	logger.Log(r.Context(), slog.LevelWarn+1, msg) // tainted message - should be flagged //@ diag("G706: Log injection via taint analysis: (*log/slog.Logger).Log")
}
