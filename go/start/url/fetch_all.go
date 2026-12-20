package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

func main() {
	urls := os.Args[1:]
	// 一个 goroutine 调用 receive 或者 send，会阻塞，直到另一个 goroutine 往 chan 中写入或读取值
	ch := make(chan string) // 和 goroutine 传递参数

	start := time.Now().UTC()
	if len(urls) != 0 {
		for i, url := range urls {
			go fetch_sin(i, url, ch) // 开启一个 goroutine
		}
		for range urls {
			// 从 channel 中读取数据
			fmt.Printf("%s", <-ch) // 接收 goroutine 结果
		}
	}
	secs := time.Since(start).Seconds()
	fmt.Printf("%f elapsed", secs)
}

func fetch_sin(i int, url string, ch chan<- string) {
	start := time.Now().UTC()
	resp, err := http.Get(url)
	if err != nil {
		fmt.Fprintf(os.Stderr, "%d, url: %s, err: %v\n", i, url, err)
	}
	nbytes, err := io.Copy(io.Discard, resp.Body) // io.Discard 类似垃圾桶
	resp.Body.Close()
	secs := time.Since(start).Seconds()
	// 往 channel 中写入数据
	ch <- fmt.Sprintf("%d\t%7f secs\tfetch: %d bytes\t%s\t\n", i, secs, nbytes, url)
}
