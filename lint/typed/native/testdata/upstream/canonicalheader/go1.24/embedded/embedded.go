package embedded

import "net/http"

type embedded struct {
	http.Header
}

func _() {
	embedded{}.Get("TT") //@ diag(re`use "Tt" instead of "TT"`)
}
