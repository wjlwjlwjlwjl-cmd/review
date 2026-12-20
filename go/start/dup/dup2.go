package dup

import (
	"bufio"
	"fmt"
	"os"
)

// 从命令行参数读取文件，打开，打印出重复行

func main() {
	files := os.Args[1:]
	counts := make(map[string]int)

	if len(files) == 0 {
		countLines(os.Stdin, counts)
	} else {
		for n, arg := range files {
			f, err := os.Open(arg)
			if err != nil {
				fmt.Fprintf(os.Stderr, "%d\t%v\n", n, err) // %v 为通用谓词，%d %s 这些占位符，在 go 中都叫做谓词
			}
			countLines(f, counts)
			f.Close()
		}
	}

	for line, n := range counts {
		fmt.Printf("%d\t%s\n", n, line)
	}
}

func countLines(f *os.File, counts map[string]int) {
	inputs := bufio.NewScanner(f)
	for inputs.Scan() {
		counts[inputs.Text()]++
	}
}
