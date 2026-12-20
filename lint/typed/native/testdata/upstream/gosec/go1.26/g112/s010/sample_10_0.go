package main

import "net/http"

func main() {
	server := &http.Server{ //@ diag("G112: Potential Slowloris Attack because ReadHeaderTimeout is not configured in the http.Server")
		Addr:              ":1234",
		ReadHeaderTimeout: 0,
	}
	if err := server.ListenAndServe(); err != nil {
		panic(err)
	}
}
