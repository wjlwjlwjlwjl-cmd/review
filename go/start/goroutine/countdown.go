package main

import (
	"fmt"
	"os"
	"time"
)

func main6() {
	tick := time.Tick(time.Duration(time.Second))
	abort := make(chan struct{})
	done := make(chan struct{})

	go func() {
		defer close(done) // close 通知所有等待这个 channel 的 goroutinue，这个channel 已经关闭不会再有值了
		for i := 10; i > 0; i-- {
			fmt.Printf("\r%3d", i)
			select {
			case <-tick:
				// do nothing
			case <-abort:
				fmt.Printf("\raborted\n")
				return
			}
		}
		fmt.Printf("\rFire")
	}()

	go func() {
		os.Stdin.Read(make([]byte, 1))
		close(abort)
	}()

	<-done
}
