package main

import (
	"fmt"
	"io"
	"log"
	"net"
	"time"
)

func main2() {
	listener, err := net.Listen("tcp", "127.0.0.1:8080")
	if err != nil {
		log.Fatal(err)
	}

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Fatal(err)
		}
		go handleConn(conn)
	}
}

func handleConn(conn net.Conn) {
	defer conn.Close()
	for {
		_, err := io.WriteString(conn, fmt.Sprintf("server's current time: %s\n", time.Now().Format(time.DateTime)))
		if err != nil {
			break
		}
		time.Sleep(time.Duration(time.Second))
	}
}
