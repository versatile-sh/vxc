package main

import (
	"log/slog"
	"net/http"
)

func handler(r *http.Request) {
	logger := slog.Default()

	// Multiple tainted attribute values - must not trigger G706.
	filePath := r.URL.Path

	logger.Log(r.Context(), slog.LevelWarn-1, "Error getting HLS file info",
		"path", filePath)
}
