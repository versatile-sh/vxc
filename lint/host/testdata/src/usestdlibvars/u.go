package usestdlibvars

import (
	"net/http"
	"time"
)

func F() {
	_, _ = http.NewRequest("GET", "/", nil) // want `"GET" can be replaced by http.MethodGet`
	var w http.ResponseWriter
	w.WriteHeader(200) // want `"200" can be replaced by http.StatusOK`
	_ = time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
	_ = "Monday"
}
