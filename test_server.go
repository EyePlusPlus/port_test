package main

import (
	"fmt"
	"net"
	"os"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "22"
	}

	listenAddr := fmt.Sprintf(":%s", port)
	listener, err := net.Listen("tcp", listenAddr)
	if err != nil {
		fmt.Printf("Failed to listen on port %s: %v\n", port, err)
	}
	defer listener.Close()

	fmt.Printf("Simple TCP server listening on port %s\n", port)

	for {
		conn, err := listener.Accept()
		if err != nil {
			fmt.Printf("Failed to accept connection: %v\n", err)
			continue
		}

		fmt.Printf("Received a connection from %s\n", conn.RemoteAddr())
		conn.Write([]byte("Connection successful\n"))
		conn.Close()
	}
}
