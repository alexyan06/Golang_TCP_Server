package main

import (
	"log"
	"net"
)

func main() {
	s := newServer()
	go s.run() // start the command processor in background

	listener, err := net.Listen("tcp", ":8888")
	if err != nil {
		log.Fatalf("unable to start server: %v", err.Error())
	}

	defer listener.Close() // close listeners
	log.Printf("Started server on :8888")

	// endless loop for accepting incoming connection

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Printf("Unable to accept connection: %s", err.Error())
			continue
		}
		// initialize create new client, start reading

		go s.newClient(conn)
	}
}
