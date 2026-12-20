package main

import (
	"net/http"
	"time"
)

func main() {
	server := &http.Server{Addr: ":1234"}
	server.ReadHeaderTimeout = 3 * time.Second
	server = &http.Server{Addr: ":5678"} //@ diag("G112: Potential Slowloris Attack because ReadHeaderTimeout is not configured in the http.Server")
	if err := server.ListenAndServe(); err != nil {
		panic(err)
	}
}
