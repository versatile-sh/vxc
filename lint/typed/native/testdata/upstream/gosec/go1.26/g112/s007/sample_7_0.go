package main

import (
	"net/http"
	"time"
)

func main() {
	server := &http.Server{Addr: ":1234"} //@ diag("G112: Potential Slowloris Attack because ReadHeaderTimeout is not configured in the http.Server")
	server.WriteTimeout = 3 * time.Second
	if err := server.ListenAndServe(); err != nil {
		panic(err)
	}
}
