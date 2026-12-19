package main

import (
	"log/slog"
	"net/http"
)

func handler(r *http.Request) {
	msg := r.URL.Query().Get("msg")
	slog.WarnContext(r.Context(), msg) // tainted message - should be flagged
}
