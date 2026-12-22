package main

import (
	"fmt"
	"time"
)

func main4() {
	nums := make(chan int)
	square := make(chan int)

	go func(nums chan<- int) {
		for i := 1; i < 10; i++ {
			nums <- i
			time.Sleep(time.Duration(time.Second))
		}
	}(nums)

	// 单方向 channel
	go func(nums <-chan int, square chan<- int) {
		for v := range nums {
			square <- v
		}
	}(nums, square)

	func() {
		for v := range square {
			fmt.Printf("%d ", v)
		}
	}()
}
