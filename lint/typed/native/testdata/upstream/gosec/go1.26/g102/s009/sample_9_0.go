package main

import (
	"log"
	"net"
)

func listen(port string) {
	l, err := net.Listen("tcp", ":"+port) //@ diag("G102: Binds to all network interfaces")
	if err != nil {
		log.Fatal(err)
	}
	defer l.Close()
}

func main() {
	listen("2000")
}
