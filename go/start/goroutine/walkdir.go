package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sync"
	"time"
)

func cancelled(done chan struct{}) bool {
	select {
	case <-done:
		return true
	default:
		return false
	}
}

func main7() {
	input := bufio.NewScanner(os.Stdin)
	nbytes := make(chan int64)
	wg := sync.WaitGroup{}
	wg.Add(1)
	sem := make(chan struct{}, 40) // 信号量，最多20个goroutine
	done := make(chan struct{})

	if !input.Scan() {
		close(nbytes)
		return
	}
	now := time.Now()
	dir := input.Text()
	go walkdir(dir, nbytes, &wg, sem, done)

	go func() {
		wg.Wait()
		close(nbytes) // close 只是广播通告不会再有消息，会唤醒所有等待的 goroutine
	}()

	go func() {
		os.Stdin.Read(make([]byte, 1))
		close(done) // done 用来广播结束运行，使用 close 而不是 send，后者指挥通知一个goroutine
	}()

	var totalByte int64 = 0
	totalFile := 0

	for {
		select {
		case <-done:
			for range nbytes {
				// 排空 nbytes
			}
			fmt.Printf("aborted")
			totalByte = 0
			totalFile = 0
			goto fin
		case nbyte, ok := <-nbytes:
			if !ok {
				goto fin
			}
			totalFile++
			totalByte += nbyte
		}
	}

fin:
	end := time.Since(now).Seconds()
	fmt.Printf("total files(normal files only): %d\ntotal bytes: %d\ntakes %f seconds\n", totalFile, totalByte, end)
}

func walkdir(dir string, nbytes chan<- int64, wg *sync.WaitGroup, sem chan struct{}, done chan struct{}) {
	if cancelled(done) {
		wg.Done()
		return
	}
	defer func() {
		wg.Done()
		<-sem
	}()
	sem <- struct{}{}

	for _, item := range dirents(dir, done) {
		if item == nil {
			continue
		}
		if item.IsDir() {
			wg.Add(1)
			go walkdir(filepath.Join(dir, item.Name()), nbytes, wg, sem, done)
		} else {
			info, err := item.Info()
			if err != nil {
				log.Print(err)
				continue
			}
			nbytes <- info.Size()
		}
	}
}

func dirents(dir string, done chan struct{}) []os.DirEntry {
	if cancelled(done) {
		return nil
	}

	dirs, err := os.ReadDir(dir)
	if err != nil {
		log.Print(err)
		return nil
	}
	return dirs
}
