package exclusions

import "net/http"

func _() {
	h := http.Header{}
	h.Add("Exclusion", "")
	h.Add("exclusioN", "") //@ diag(re`use "Exclusion" instead of "exclusioN"`)
}
