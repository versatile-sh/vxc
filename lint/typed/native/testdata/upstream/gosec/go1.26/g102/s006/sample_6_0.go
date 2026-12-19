package main

import (
	"crypto/tls"
	"log"
)

const addr = "[::]:2000"

func main() {
	l, err := tls.Listen("tcp", addr, &tls.Config{}) //@ diag("G102: Binds to all network interfaces")
	if err != nil {
		log.Fatal(err)
	}
	defer l.Close()
}
