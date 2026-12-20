package dup

import (
	"bufio"
	"fmt"
	"os"
)

func main_() {
	counts := make(map[string]int) // 创建可直接使用的 切片(slice)、映射(map)、通道(chan)
	inputs := bufio.NewScanner(os.Stdin)

	for inputs.Scan() {
		counts[inputs.Text()]++
	}

	for line, id := range counts {
		fmt.Println("%d\t%s", id, line)
	}
}
