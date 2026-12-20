package util

import "fmt"

// go 没有 cpp、java 的 private、public、protected 这种，通过函数首字母大小写区分
func MyAdd(a int, b int) int {
	return a + b
}

func mySub(a int, b int) int {
	s := `hello
	world`
	fmt.Println(s)
	return a - b
}
