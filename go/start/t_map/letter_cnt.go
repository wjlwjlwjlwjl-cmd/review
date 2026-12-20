package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
)

func main() {
	count := make(map[string]int)
	input := bufio.NewScanner(os.Stdin)
	fmt.Print("(exit to quit)>>")

	for input.Scan() {
		var raw string
		raw = input.Text()
		if raw == "exit" {
			break
		}
		for _, ch := range raw {
			count[string(ch)]++
		}
		for k, v := range count {
			fmt.Printf("key: %s, count: %d\n", k, v)
		}
		clear(count) // go 1.21+，其他方法包括重新 make，遍历 delete（这种方式不保证后续是否遍历到这个key）
		fmt.Print("(exit to quit)>>")
	}

	if err := input.Err(); err != nil {
		log.Fatal(err)
	}

	fmt.Println()
}
