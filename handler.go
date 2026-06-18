
package main

import (
	"fmt"
	"net"
)

func handleConnection(conn net.Conn) {
	defer conn.Close() // ensure the connection is closed when the function exits

	fmt.Println("Client connected:", conn.RemoteAddr()) // print the client's remote address

	buf := make([]byte, 1024) // create a buffer to hold incoming data
	for {
		n, err := conn.Read(buf) // read data from the connection into the buffer
		if err != nil {
			fmt.Println("Error reading from connection:", err) // handle error if reading from connection fails
			return
		}

		fmt.Printf("Received data: %s\n", string(buf[:n])) // print the received data as a string

		_, err = conn.Write(buf[:n]) // write the same data back to the client (echo)
		if err != nil {
			fmt.Println("Error writing to connection:", err) // handle error if writing to connection fails
			return
		}

		fmt.Println("Echoed:", string(buf[:n])) // print the echoed data
	}
}	