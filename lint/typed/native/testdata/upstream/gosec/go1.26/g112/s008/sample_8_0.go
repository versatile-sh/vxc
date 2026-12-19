package main

import (
	"net/http"
	"time"
)

func main() {
	public := &http.Server{Addr: ":1234"} //@ diag("G112: Potential Slowloris Attack because ReadHeaderTimeout is not configured in the http.Server")
	internal := &http.Server{Addr: ":5678"}
	internal.ReadHeaderTimeout = 3 * time.Second
	go func() { _ = internal.ListenAndServe() }()
	if err := public.ListenAndServe(); err != nil {
		panic(err)
	}
}
