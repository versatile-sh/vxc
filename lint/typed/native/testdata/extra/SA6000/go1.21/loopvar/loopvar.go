package loopvar

import (
	"net/http"
	"regexp"
	"time"
)

func loops(xs []string) []func() {
	var fs []func()
	for _, x := range xs {
		fs = append(fs, func() {
			regexp.MatchString("closure in a loop", x)
		})
		regexp.MatchString("go1.21 loop", x)
	}
	for i := 0; i < 3; i++ {
		fs = append(fs, func() { _ = i })
		time.Parse("2006-13-02", "")
	}
	http.ListenAndServe(":99999", nil)
	http.ListenAndServe("localhost:http", nil)
	http.ListenAndServe("localhost:-http", nil)
	http.ListenAndServeTLS("[::1]:", "", "", nil)
	return fs
}
