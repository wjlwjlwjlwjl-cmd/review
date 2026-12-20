package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	fmt.Println("Hello World")
	var s string // 会被初始化为对应类型零值
	seq := "|"

	// go 只有这一种循环
	for i := 0; i < len(os.Args); i++ {
		s += seq + os.Args[i] // go 的 string 是只读的，+= 会开辟新空间，将原来的字符串和新的串拷贝过去
		seq = "|"
	}
	fmt.Println(s)

	// 在某个区间上遍历（range）
	var s2 string = ""
	for _, e2 := range os.Args[0:] {
		s2 += seq + e2 //
	}
	fmt.Println(s2)

	fmt.Println(strings.Join(os.Args[0:], " ")) // join 会根据所有切片计算最后的总大小，一次拷贝过去
}
