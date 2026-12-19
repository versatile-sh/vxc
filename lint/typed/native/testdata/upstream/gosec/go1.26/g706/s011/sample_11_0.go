package main

import (
	"log/slog"
	"net/http"
)

func handler(r *http.Request) {
	// Exact pattern from issue #1622, but for Context - must not trigger G706.
	fileExtension := r.URL.Query().Get("ext")
	slog.WarnContext(r.Context(), "Error getting FS to serve",
		"ext", fileExtension,
		"path", r.URL.Path)
}
