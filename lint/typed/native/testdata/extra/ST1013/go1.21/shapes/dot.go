package shapes

import . "net/http"

func dotted(w ResponseWriter) {
	Error(w, "x", 503)
}
