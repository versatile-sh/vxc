package main

import (
	"log/slog"
	"net/http"
)

func handler(r *http.Request) {
	logger := slog.Default()

	// Exact pattern from issue #1622 - must not trigger G706.
	fileExtension := r.URL.Query().Get("ext")
	logger.Warn("Error getting FS to serve",
		"ext", fileExtension,
		"path", r.URL.Path)
}
