package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
)

func main() {

	// Connect to server
	conn, err := net.Dial("tcp", "localhost:8080")
	if err != nil {
		fmt.Println("Connection error:", err)
		return
	}
	defer conn.Close()

	fmt.Println("Connected to server.")

	// Start goroutine to read from server
	go readFromServer(conn)

	var state int

	for {
		fmt.Println("\n1. Send message to server")
		fmt.Println("2. Quit connection")
		fmt.Scanf("%d", &state)

		switch state {

		case 1:
			message := serverInput()
			_, err = conn.Write(message)
			if err != nil {
				fmt.Println("Write error:", err)
				return
			}

		case 2:
			fmt.Println("Closing connection...")
			return

		default:
			fmt.Println("Please enter a valid input")
		}
	}
}

func readFromServer(conn net.Conn) {
	buf := make([]byte, 1024)

	for {
		n, err := conn.Read(buf)
		if n > 0 {
			fmt.Print("Server: ", string(buf[:n]))
		}
		if err != nil {
			fmt.Println("\nServer disconnected.")
			return
		}
	}
}

func serverInput() []byte {
	reader := bufio.NewReader(os.Stdin)

	fmt.Println("Enter message: ")
	text, _ := reader.ReadString('\n')

	return []byte(text)
}
