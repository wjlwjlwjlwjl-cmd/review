package main

import (
	"fmt"
	"sort"
)

func main1() {
	// 字面值创建；key 必须可比较
	ages := map[string]int{"alice": 31, "charlie": 34}

	// 读取不存在的 key 返回零值；+= / ++ 可直接作用
	ages["bob"]++
	ages["bob"] += 10

	// v, ok 区分"不存在"和"零值"
	if v, ok := ages["dave"]; !ok {
		fmt.Println("dave 不在 map 里, v =", v) // 0
	}

	// delete 是内置函数, 删不存在的 key 也安全
	delete(ages, "nobody")

	// 元素不可取址: _ = &ages["bob"] // compile error

	// 遍历顺序随机, 要排序需手动取 key 再 sort
	keys := make([]string, 0, len(ages))
	for k := range ages {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		fmt.Printf("%s\t%d\n", k, ages[k])
	}

	// map 之间不能 ==, 只能和 nil 比
	var empty map[string]int
	fmt.Println(empty == nil, len(empty)) // true 0 (nil map 可安全读)
	// empty["x"] = 1 // panic: assignment to entry in nil map

	// 无 set 类型: map[K]bool 当集合
	seen := make(map[string]bool)
	seen["x"] = true
	fmt.Println(seen["x"], seen["y"]) // true false

	// 嵌套 map 惰性初始化
	graph := make(map[string]map[string]bool)
	edges := graph["a"]
	if edges == nil { // 嵌套 map 如果内部的 map 还没初始化，直接写入会 panic
		edges = make(map[string]bool)
		graph["a"] = edges
	}
	edges["b"] = true
	fmt.Println(graph["a"]["b"], graph["c"]["d"]) // true false (nil 中间层读取安全)
}
