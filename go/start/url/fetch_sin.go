package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
)

func main_sin() {
	urls := os.Args[1:]
	if len(urls) != 0 {
		for _, url := range urls {
			resp, err := http.Get(url) // 返回一个 resp 响应流
			if err != nil {
				fmt.Fprintf(os.Stderr, "url: %s, err: %v\n", url, err)
				continue
			}
			b, err := io.ReadAll(resp.Body)
			if err != nil {
				fmt.Fprintf(os.Stderr, "url: %s, err: %v\n", url, err)
				resp.Body.Close()
				continue
			}
			fmt.Printf("url: %s, resp: %s\n", url, b)
			resp.Body.Close()
		}
	}
}
