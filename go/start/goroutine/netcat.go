package main

import (
	"io"
	"log"
	"net"
	"os"
)

// 可使用 nc -l 8000 在 8000 临时建立一个监听，会回显接收到的内容

// must 标识出错就 panic
func mustCopy(dst io.Writer, src io.Reader) {
	if _, err := io.Copy(dst, src); err != nil {
		log.Fatal(err)
	}
}

func main3() {
	conn, err := net.Dial("tcp", "localhost:8000")
	if err != nil {
		log.Fatal(err)
	}
	done := make(chan struct{})
	go func() {
		io.Copy(os.Stdout, conn) // 从连接读到标准输出
		done <- struct{}{}
	}()
	mustCopy(conn, os.Stdin)
	conn.Close()
	<-done
}
