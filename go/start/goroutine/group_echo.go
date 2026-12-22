package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
)

func main8() {
	listener, err := net.Listen("tcp", "localhost:8000")
	if err != nil {
		log.Fatal(err)
	}

	go broadcaster()

	fmt.Printf("Server start Successfully on localhost:8000\n")
	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Print(err)
		}
		go handleConnCli(conn)
	}
}

type client chan string

var (
	entering = make(chan client)
	leaving  = make(chan client)
	messages = make(chan string)
)

func broadcaster() {
	clis := make(map[client]bool) // 表示是否在线，给所有在线的用户推送

	for {
		select {
		case msg := <-messages:
			for cli := range clis {
				cli <- msg
			}
		case cli := <-entering:
			clis[cli] = true
		case cli := <-leaving:
			delete(clis, cli)
			close(cli)
		}
	}
}

func handleConnCli(conn net.Conn) {
	// 处理客户端连接
	cli := make(chan string)
	go clientWriter(conn, cli) // 客户端写消息

	who := conn.RemoteAddr().String()
	welcome_msg := fmt.Sprintf("You are %s, welcome!\n", who)
	cli <- welcome_msg

	entering <- cli
	aware_msg := fmt.Sprintf("%s has Arrived!", who)
	messages <- aware_msg // 所有人通知上线消息

	input := bufio.NewScanner(conn)
	for input.Scan() {
		msg := input.Text()
		messages <- who + ": " + msg
	}

	leaving <- cli
	messages <- who + " has left"
	conn.Close()
}

func clientWriter(conn net.Conn, cli chan string) {
	for msg := range cli {
		fmt.Fprintln(conn, msg)
	}
}
