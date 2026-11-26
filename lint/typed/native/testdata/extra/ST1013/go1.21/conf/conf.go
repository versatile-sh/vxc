package conf

import "net/http"

func conf(w http.ResponseWriter) {
	http.Error(w, "x", 404)
	http.Error(w, "x", 500)
	http.Error(w, "x", 418)
}
