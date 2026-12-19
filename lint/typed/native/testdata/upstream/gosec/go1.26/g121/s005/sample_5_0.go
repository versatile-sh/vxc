package main

import "net/http"

func handler(w http.ResponseWriter, r *http.Request) {
	_ = w
	var cop http.CrossOriginProtection

	run := func() {
		pattern := r.URL.Query().Get("bypass")
		cop.AddInsecureBypassPattern(pattern)
	}

	run()
}
