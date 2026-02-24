package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
)

func main() {

	ln, err := net.Listen("tcp", ":8080")
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	defer ln.Close()

	fmt.Println("Server listening on port 8080")

	for {
		conn, err := ln.Accept()
		if err != nil {
			fmt.Println("Accept error:", err)
			continue
		}

		fmt.Println("New connection established")

		// Handle each client in a goroutine
		go handleConnection(conn)
	}
}

func handleConnection(conn net.Conn) {
	defer conn.Close()

	// Start goroutine to read client messages
	go readFromClient(conn)

	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Println("\n1. Send message to client")
		fmt.Println("2. Close connection")

		var state int
		fmt.Scanf("%d", &state)

		switch state {

		case 1:
			fmt.Println("Enter message: ")
			text, _ := reader.ReadString('\n')

			_, err := conn.Write([]byte(text))
			if err != nil {
				fmt.Println("Write error:", err)
				return
			}

		case 2:
			fmt.Println("Closing connection...")
			return

		default:
			fmt.Println("Invalid option")
		}
	}
}

func readFromClient(conn net.Conn) {
	buf := make([]byte, 1024)

	for {
		n, err := conn.Read(buf)
		if n > 0 {
			fmt.Print("Client: ", string(buf[:n]))
		}
		if err != nil {
			fmt.Println("\nClient disconnected.")
			return
		}
	}
}
