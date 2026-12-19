package main

import (
	"log"
	"net"
)

func main() {
	l, err := net.Listen("tcp", listenAddr)
	if err != nil {
		log.Fatal(err)
	}
	defer l.Close()
}
