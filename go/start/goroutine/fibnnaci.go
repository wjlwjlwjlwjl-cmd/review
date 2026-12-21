package main

import (
	"fmt"
	"os"
	"time"
)

func main() {
	go spinner()
	n := fib(45)
	fmt.Fprintf(os.Stdout, "\r%d", n)
}

func spinner() {
	for {
		for _, ch := range "|/-\\" {
			fmt.Printf("\r%c", ch)
			time.Sleep(time.Duration(100 * time.Millisecond))
		}
	}
}

func fib(n int) int {
	if n == 0 {
		return 1
	}
	if n == 1 {
		return 1
	}
	return fib(n-1) + fib(n-2)
}
