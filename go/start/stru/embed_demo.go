package main

import "fmt"

type Point struct{ X, Y int }

func (p Point) String() string { return fmt.Sprintf("Point(%d,%d)", p.X, p.Y) }

type Circle struct {
	Point // 匿名嵌入: 字段名默认就是类型名 Point
	R     int
}

type Wheel struct {
	Circle // 匿名嵌入: 字段名默认就是类型名 Circle
	Spokes int
}

func main1() {
	// 字面值没有"简写匿名成员"的语法, 必须按嵌套结构写
	w := Wheel{
		Circle: Circle{
			Point: Point{X: 8, Y: 8},
			R:     5,
		},
		Spokes: 20,
	}

	// 提升(短路): 可以直接点到底层字段, 中间层省略
	w.X = 42
	fmt.Println(w.X, w.R, w.Spokes) // 42 5 20

	// 完整路径仍然有效, 只是不用写
	w.Circle.Point.Y = 99
	fmt.Println(w.Circle.Point.Y) // 99

	// 方法也被提升: Circle 通过嵌入 Point 得到 String()
	fmt.Println(w.String()) // Point(42,99)
	fmt.Println(w.Point.String()) // 等价写法

	// 关键: 外层也能有自己的同名方法, 但那是"外层的方法", 不是重写
	// (没有虚函数/多态, 传 Circle 给接受 Point 的地方不会发生)
}
