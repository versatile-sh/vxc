package alias

import "net/http"

type myHeader = http.Header

func _() {
	myHeader{}.Get("TT") //@ diag(re`use "Tt" instead of "TT"`)
}
