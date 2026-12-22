package main

import (
	"fmt"
	"math/rand"
	"sync"
)

func main5() {
	sz := make([]int32, 5)
	sz[0] = 10
	sz[1] = 11
	sz[2] = 12
	sz[3] = 13
	sz[4] = 14
	work(sz)
}

func work(sz []int32) int32 {
	var total int32 = 0
	sizes := make(chan int32)
	wg := sync.WaitGroup{}

	for _, n := range sz {
		wg.Add(1)
		go func() {
			defer wg.Done()
			val := rand.Int31n(n)
			sizes <- val
		}()
	}

	go func() {
		wg.Wait()
		close(sizes)
	}()

	for val := range sizes {
		total += val
	}
	fmt.Println(total)

	return total
}
