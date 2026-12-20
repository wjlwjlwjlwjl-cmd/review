package main

import "fmt"

type Benz struct {
	name string
	desc string
}

type Audi struct {
	name string
	desc string
}

type CarB struct {
	Benz // 嵌套时类型名就是字段名，是组合
}

type CarA struct {
	Audi
}

func (a CarA) GetDesc() string { // 将方法绑定到对象
	return fmt.Sprintf("%s: %s", a.name, a.desc) // 可以跨过中间层访问
}
func (b CarB) GetDesc() string {
	return fmt.Sprintf("%s: %s", b.name, b.desc)
}

func main() {
	carB := CarB{
		Benz: Benz{
			name: "Benz",
			desc: "体验",
		},
	}
	fmt.Println(carB.GetDesc())

	carA := CarA{
		Audi: Audi{
			name: "Audi",
			desc: "操控",
		},
	}
	fmt.Println(carA.GetDesc())
}
