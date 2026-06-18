package main

import (
	"net"
)

func main() {
	// Listen on TCP port 8080 on all interfaces.
	listener , err := net.Listen("tcp", ":8080") // go functions always return value and error
	// error handling immeadiately after function call
	if err!= nil {
		panic(err) // panic is a built in function that stops the program and prints the error message
		// basically crash the program 
		// possible reasons port already in use, no permissions to bind to the port, network issues, etc.
	}
	
	
	for {
		conn, err := listener.Accept() // wait for a client to connect and accept the connection
		if err != nil {
			panic(err) // handle error if accepting connection fails
		}
		// handle the connection in a new goroutine (concurrent execution)
		go handleConnection(conn) // call the handleConnection function in a new goroutine to handle the client connection concurrently
	}
}