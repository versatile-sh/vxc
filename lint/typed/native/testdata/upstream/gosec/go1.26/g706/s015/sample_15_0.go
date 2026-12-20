package main

import (
	"log/slog"
	"net/http"
)

func handler(r *http.Request) {
	// Multiple tainted attribute values - must not trigger G706.
	filePath := r.URL.Path

	slog.LogAttrs(r.Context(), slog.LevelWarn-1, "Error getting HLS file info",
		slog.String("path", filePath))
}
