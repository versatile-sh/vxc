package main

import (
	"log/slog"
	"net/http"
)

func handler(r *http.Request) {
	// Multiple tainted attribute values - must not trigger G706.
	filePath := r.URL.Path
	slog.WarnContext(r.Context(), "Error getting HLS file info",
		"path", filePath)
}
