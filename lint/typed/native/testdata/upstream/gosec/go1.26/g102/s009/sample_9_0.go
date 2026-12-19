package main

import (
	"log"
	"net"
)

func listen(port string) {
	l, err := net.Listen("tcp", ":"+port)
	if err != nil {
		log.Fatal(err)
	}
	defer l.Close()
}

func main() {
	listen("2000")
}
