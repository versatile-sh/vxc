//line conf/elsewhere.go:1
package moved

import (
	"net/http"

	. "example.com/lib"
	. "fmt"
)

var rootId, myRoot, fooRoot, myFoo, apiKey, aclList, myTs, httpUrl int

func handle(w http.ResponseWriter, r *http.Request) {
	http.Error(w, Sprint(Value), 418)
	http.Error(w, "x", 200)
	http.Error(w, "x", 404)
	http.Error(w, "x", 201)
	http.Redirect(w, r, "/", 301)
}
