package main

import (
    "fmt"
    "net"
)

func main() {
    // Connect to the server
    conn, err := net.Dial("tcp", "localhost:8080")
    if err != nil {
        fmt.Println(err)
        return
    }

    // Send some data to the server
    _, err = conn.Write([]byte("Hello, server!"))
    if err != nil {
        fmt.Println(err)
        return
    }
	
	buf := make([]byte, 2)

	for {
		n, err := conn.Read(buf)
		if n > 0 {
			fmt.Print(string(buf[0:n])) // print only the bytes actually read converts buf to string
		}
		if err != nil {
			break // client closed connection -> message finished
		}
	}
	fmt.Println()

    // Close the connection
    conn.Close()
}
