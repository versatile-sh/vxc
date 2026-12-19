package main

import (
	"log"
	"net"
)

func listen(host, port string) {
	l, err := net.Listen("tcp", host+":"+port)
	if err != nil {
		log.Fatal(err)
	}
	defer l.Close()
}

func main() {
	listen("localhost", "2000")
}
