package main

import (
	"fmt"
	"os"
	"time"
)

func main1() {
	ch := make(chan int)
	done := make(chan struct{})
	go spinner(done)
	go fib(45, ch)
	fmt.Fprintf(os.Stdout, "\r%d", <-ch)
	close(done)
}

func spinner(done chan struct{}) {
	for {
		select {
		case <-done:
			return
		default:
			for _, cha := range "|/-\\" {
				fmt.Printf("\r%c", cha)
				time.Sleep(time.Duration(100 * time.Millisecond))
			}
		}
	}
}

func fib(num int, ch chan<- int) {
	var recur func(int) int
	recur = func(n int) int {
		if n == 1 {
			return 1
		}
		if n == 0 {
			return 1
		}
		return recur(n-1) + recur(n-2)
	}
	ch <- recur(num)
}
