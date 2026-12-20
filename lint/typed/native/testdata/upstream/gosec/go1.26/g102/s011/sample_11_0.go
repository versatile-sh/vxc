package main

import (
	"log"
	"net"
)

func main() {
	l, err := net.Listen("tcp", listenAddr) //@ diag("G102: Binds to all network interfaces")
	if err != nil {
		log.Fatal(err)
	}
	defer l.Close()
}
