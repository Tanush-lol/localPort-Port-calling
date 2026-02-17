package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
)

func main()  {
	ln,err := net.Listen("tcp",":8080")
	if (err!=nil){
		fmt.Println(err)
		return
	}
	
	//accepting incomming connections
	for{
		conn,err := ln.Accept()
		if err!= nil{
			fmt.Println(err)
			continue
		}
		fmt.Println("connection established")
		
		for{
			var state int = 1
			fmt.Println("1.sending message to the client port")
			fmt.Println("2.quit the connection")
			fmt.Scanf("%d",&state)

			switch state {
			case 1:
				inputChannel:=make(chan []byte)
				go func ()  {
				inputChannel <- serverInput()
				}()

		message:= <-inputChannel
		_,err=conn.Write(message)
		

			case 2:

			go hanleConnection(conn)
			}
			
		}
		
		//handle the connections
	}
	
}

func hanleConnection(conn net.Conn) {

	defer conn.Close()
buf := make([]byte, 2) 
for { 
	n, err := conn.Read(buf)
	if n > 0{ 
			fmt.Print(string(buf[0:n])) // print only the bytes actually read converts buf 				to string 
		}
	if err != nil{ 
			break // client closed connection -> message finished
		} 
	}
	fmt.Println()
}

func serverInput() []byte {
	reader:=bufio.NewReader(os.Stdin)
	for{
		fmt.Println("enter string from server ")
		text,_:=reader.ReadString('\n')

		return []byte(text)
	}
}



